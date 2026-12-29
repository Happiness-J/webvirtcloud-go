package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

type libraryImage struct {
	Name      string
	Path      string
	Kind      string
	Category  string
	Size      string
	Apparent  string
	Allocated string
	Sparse    bool
	SHA256    string
}

func listLibraryImages(dir, query, category string) ([]libraryImage, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	query = strings.ToLower(strings.TrimSpace(query))
	category = strings.TrimSpace(category)
	out := make([]libraryImage, 0)
	for _, entry := range entries {
		if entry.IsDir() || !validLibraryName(entry.Name()) {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if !validInstallISO(dir, path) && !validLibraryDisk(dir, path) {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		size := info.Size()
		if size < 0 {
			size = 0
		}
		// #nosec G115 -- regular file size was clamped to >= 0 above, so the conversion cannot overflow.
		apparent := uint64(size)
		allocated := libraryAllocated(info)
		item := libraryImage{
			Name: entry.Name(), Path: path, Kind: libraryKind(entry.Name()), Category: libraryCategory(entry.Name()),
			Size: formatBytes(apparent), Apparent: formatLibraryBytes(apparent), Allocated: formatLibraryBytes(allocated),
			Sparse: librarySparse(apparent, allocated),
		}
		if category != "" && category != "all" && item.Category != category {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(item.Name), query) {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

func formatLibraryBytes(value uint64) string {
	if value == 0 {
		return "0 B"
	}
	return formatBytes(value)
}

func libraryAllocated(info os.FileInfo) uint64 {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat == nil || stat.Blocks < 0 {
		size := info.Size()
		if size < 0 {
			return 0
		}
		return uint64(size)
	}
	// st_blocks counts 512-byte units allocated for data and for the file's
	// own metadata. A small qcow2 is metadata-heavy, so the raw product can
	// exceed the logical size without the file being dense. Compare against
	// the logical size before calling it sparse.
	return uint64(stat.Blocks) * 512
}

// librarySparse reports a hole-backed file. Allocation above the logical size
// is metadata overhead, not a sparse disk.
func librarySparse(apparent, allocated uint64) bool {
	return allocated+4096 < apparent
}

func libraryKind(name string) string {
	if strings.HasSuffix(strings.ToLower(name), ".iso") {
		return "ISO"
	}
	return "磁盘"
}

func libraryCategory(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "virtio"):
		return "virtio"
	case strings.Contains(lower, "guest-agent") || strings.Contains(lower, "guestagent"):
		return "guest-agent"
	case strings.HasSuffix(lower, ".iso"):
		return "installer"
	default:
		return "disk"
	}
}

func validLibraryName(name string) bool {
	if name == "" || len(name) > 128 || strings.Contains(name, "..") || strings.HasPrefix(name, ".") {
		return false
	}
	lower := strings.ToLower(name)
	if !(strings.HasSuffix(lower, ".iso") || strings.HasSuffix(lower, ".qcow2") || strings.HasSuffix(lower, ".raw") || strings.HasSuffix(lower, ".vmdk")) {
		return false
	}
	for _, r := range name {
		if !(r == '.' || r == '_' || r == '-' || r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z') {
			return false
		}
	}
	return true
}

func validLibraryDisk(dir, path string) bool {
	lower := strings.ToLower(path)
	if !(strings.HasSuffix(lower, ".qcow2") || strings.HasSuffix(lower, ".raw") || strings.HasSuffix(lower, ".vmdk")) || strings.Contains(path, "..") {
		return false
	}
	root := filepath.Clean(dir)
	clean := filepath.Clean(path)
	rel, err := filepath.Rel(root, clean)
	return err == nil && rel != "." && !strings.HasPrefix(rel, "..") && !filepath.IsAbs(rel)
}

func librarySHA256(dir, name string) (string, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	file, err := root.Open(name) // #nosec G304 -- name is validated and opened relative to the image directory root.

	if err != nil {
		return "", err
	}
	defer file.Close()
	sum := sha256.New()
	if _, err := io.Copy(sum, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(sum.Sum(nil)), nil
}

const libraryUploadLimit int64 = 512 << 20

func saveLibraryUpload(dir, name string, body io.Reader, limit int64) error {
	return saveLibraryBody(dir, name, body, limit, -1, nil)
}

var libraryNameLocks sync.Map

func lockLibraryName(name string) func() {
	value, _ := libraryNameLocks.LoadOrStore(name, &sync.Mutex{})
	mu := value.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

// saveLibraryBody removes the file unless the whole body is saved. A known
// size that ends early is a short download, not a successful image. Downloads
// land in a sibling temporary name and replace the published name only after
// the body and checksum succeed, so a second fetch of the same name cannot
// truncate a file another fetch already finished.
func saveLibraryBody(dir, name string, body io.Reader, limit, expected int64, deadline <-chan struct{}) error {
	return saveLibraryBodyChecksum(dir, name, body, limit, expected, "", deadline)
}

func saveLibraryBodyChecksum(dir, name string, body io.Reader, limit, expected int64, checksum string, deadline <-chan struct{}) error {
	if !validLibraryName(name) {
		return fmt.Errorf("文件名只允许字母、数字、点和短横线")
	}
	unlock := lockLibraryName(name)
	defer unlock()
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("镜像目录不可用")
	}
	defer root.Close()
	temp := libraryTempName(name)
	file, err := root.OpenFile(temp, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("无法保存镜像")
	}
	written, copyErr := copyLibraryBody(file, io.LimitReader(body, limit+1), deadline)
	sum := ""
	if copyErr == nil && written <= limit && (expected < 0 || written == expected) {
		if _, seekErr := file.Seek(0, io.SeekStart); seekErr != nil {
			copyErr = seekErr
		} else {
			hash := sha256.New()
			if _, hashErr := io.Copy(hash, file); hashErr != nil {
				copyErr = hashErr
			} else {
				sum = hex.EncodeToString(hash.Sum(nil))
			}
		}
	}
	closeErr := file.Close()
	short := expected >= 0 && written != expected
	if copyErr != nil || closeErr != nil || written > limit || short {
		_ = root.Remove(temp)
	}
	if errors.Is(copyErr, errLibraryStalled) {
		return fmt.Errorf("镜像下载超时")
	}
	if short && (copyErr == nil || errors.Is(copyErr, io.ErrUnexpectedEOF) || errors.Is(copyErr, io.EOF)) {
		return fmt.Errorf("镜像下载不完整")
	}
	if copyErr != nil || closeErr != nil {
		return fmt.Errorf("保存镜像失败")
	}
	if written > limit {
		return fmt.Errorf("镜像超过大小限制")
	}
	if short {
		return fmt.Errorf("镜像下载不完整")
	}
	if checksum != "" && !strings.EqualFold(sum, checksum) {
		_ = root.Remove(temp)
		return fmt.Errorf("SHA256 校验失败")
	}
	if err := libraryBodyFormat(name, file.Name()); err != nil {
		_ = root.Remove(temp)
		return err
	}
	if err := publishLibraryFile(root, temp, name); err != nil {
		_ = root.Remove(temp)
		return err
	}
	return nil
}

func libraryBodyFormat(name, path string) error {
	file, err := os.Open(path) // #nosec G304 -- path is the exclusive temp file created inside the image directory root.
	if err != nil {
		return fmt.Errorf("无法保存镜像")
	}
	defer file.Close()
	header := make([]byte, 0x8006)
	n, err := io.ReadFull(file, header)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return fmt.Errorf("无法保存镜像")
	}
	header = header[:n]
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, ".raw"):
		return nil
	case strings.HasSuffix(lower, ".qcow2"):
		if n >= 4 && string(header[:4]) == "QFI\xfb" {
			return nil
		}
	case strings.HasSuffix(lower, ".vmdk"):
		if n >= 4 && string(header[:4]) == "KDMV" {
			return nil
		}
	case strings.HasSuffix(lower, ".iso"):
		if n == 0 {
			return fmt.Errorf("ISO 文件是空的")
		}
		if len(header) >= 0x8006 && string(header[0x8001:0x8006]) == "CD001" {
			return nil
		}
	}
	return fmt.Errorf("镜像格式与文件名不符")
}

func publishLibraryFile(root *os.Root, temp, name string) error {
	if _, err := root.Stat(name); err == nil {
		return fmt.Errorf("同名镜像已存在")
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("无法保存镜像")
	}
	if err := root.Rename(temp, name); err != nil {
		return fmt.Errorf("无法保存镜像")
	}
	return nil
}

func libraryTempName(name string) string {
	sum := sha256.Sum256([]byte(name + ":" + time.Now().Format(time.RFC3339Nano)))
	return "part-" + hex.EncodeToString(sum[:8]) + ".tmp"
}

var errLibraryStalled = errors.New("library download stalled")

func copyLibraryBody(dst io.Writer, src io.Reader, deadline <-chan struct{}) (int64, error) {
	type readResult struct {
		n   int
		err error
	}
	buf := make([]byte, 32*1024)
	var written int64
	for {
		done := make(chan readResult, 1)
		go func() {
			n, err := src.Read(buf)
			done <- readResult{n: n, err: err}
		}()
		idle := time.NewTimer(2 * time.Second)
		var result readResult
		select {
		case result = <-done:
			if !idle.Stop() {
				<-idle.C
			}
		case <-idle.C:
			return written, errLibraryStalled
		case <-deadline:
			if !idle.Stop() {
				select {
				case <-idle.C:
				default:
				}
			}
			return written, errLibraryStalled
		}
		if result.n > 0 {
			nw, writeErr := dst.Write(buf[:result.n])
			written += int64(nw)
			if writeErr != nil {
				return written, writeErr
			}
		}
		if result.err != nil {
			if errors.Is(result.err, io.EOF) {
				return written, nil
			}
			return written, result.err
		}
	}
}

func librarySources() map[string]string {
	return map[string]string{
		"virtio": "https://fedorapeople.org/groups/virt/virtio-win/direct-downloads/stable-virtio/virtio-win.iso",
	}
}

func fetchLibraryURL(dir, name, source, rawURL, checksum string) error {
	if !validLibraryName(name) {
		return fmt.Errorf("文件名只允许字母、数字、点和短横线")
	}
	if strings.TrimSpace(rawURL) == "" {
		if strings.TrimSpace(source) != "virtio" {
			return fmt.Errorf("只允许拉取预置镜像")
		}
		return downloadPresetLibrary(dir, name, checksum)
	}
	if err := localFetchAllowed(rawURL); err != nil {
		return err
	}
	return downloadLocalLibrary(dir, name, checksum)
}

// libraryFetchTarget keeps preset downloads on their fixed HTTPS URL. A typed
// address may be HTTPS, or HTTP only when it is already a loopback host.
func libraryFetchTarget(source, rawURL string) (string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		target, ok := librarySources()[strings.TrimSpace(source)]
		if !ok {
			return "", fmt.Errorf("只允许拉取预置镜像")
		}
		return target, nil
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host == "" || parsed.User != nil {
		return "", fmt.Errorf("镜像地址无效")
	}
	switch parsed.Scheme {
	case "http":
		if err := fetchHostAllowed(parsed.Hostname(), false); err != nil {
			return "", err
		}
	case "https":
		if err := fetchHostAllowed(parsed.Hostname(), true); err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("镜像地址只允许 HTTPS 或本机 HTTP")
	}
	return parsed.String(), nil
}

func fetchHostAllowed(host string, https bool) error {
	host = strings.Trim(host, "[]")
	if ip := net.ParseIP(host); ip != nil {
		return fetchIPAllowed(ip, https)
	}
	if !https {
		if strings.EqualFold(host, "localhost") {
			return nil
		}
		return fmt.Errorf("HTTP 只允许本机地址")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(ips) == 0 {
		return fmt.Errorf("无法解析镜像地址")
	}
	for _, item := range ips {
		if err := fetchIPAllowed(item.IP, true); err != nil {
			return err
		}
	}
	return nil
}

func fetchIPAllowed(ip net.IP, https bool) error {
	if !https {
		if ip.IsLoopback() {
			return nil
		}
		return fmt.Errorf("HTTP 只允许本机地址")
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() || !ip.IsGlobalUnicast() {
		return fmt.Errorf("HTTPS 不接受本机或内网地址")
	}
	return nil
}

func localFetchAllowed(rawURL string) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.Scheme != "http" {
		return fmt.Errorf("镜像地址只允许 HTTPS 或本机 HTTP")
	}
	host := parsed.Hostname()
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		if !strings.EqualFold(host, "localhost") {
			return fmt.Errorf("HTTP 只允许本机地址")
		}
	}
	if (parsed.Host != "127.0.0.1:45959" && parsed.Host != "localhost:45959") || parsed.EscapedPath() != "/guest.iso" || parsed.RawQuery != "" {
		return fmt.Errorf("本机拉取只接受固定地址")
	}
	return nil
}

func libraryHTTPClient(check func(*http.Request, []*http.Request) error) *http.Client {
	return &http.Client{CheckRedirect: check, Transport: &http.Transport{
		Proxy: nil, ResponseHeaderTimeout: 30 * time.Second,
	}}
}

func downloadPresetLibrary(dir, name, checksum string) error {
	return readLibraryResponse(dir, name, checksum, func() (*http.Response, error) {
		return libraryHTTPClient(refusePresetRedirect).Get("https://fedorapeople.org/groups/virt/virtio-win/direct-downloads/stable-virtio/virtio-win.iso")
	})
}

func downloadLocalLibrary(dir, name, checksum string) error {
	return readLibraryResponse(dir, name, checksum, func() (*http.Response, error) {
		return libraryHTTPClient(refuseLibraryRedirect).Get("http://127.0.0.1:45959/guest.iso")
	})
}

func refuseLibraryRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 3 {
		return fmt.Errorf("镜像地址重定向过多")
	}
	return fmt.Errorf("镜像地址重定向到了其它网络")
}

// refusePresetRedirect rejects the stable virtio URL's current downgrade to
// plain HTTP. That is a publisher change, not a redirect to an arbitrary host.
func refusePresetRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 3 {
		return fmt.Errorf("镜像地址重定向过多")
	}
	if req != nil && req.URL != nil && req.URL.Scheme == "http" {
		return fmt.Errorf("预置镜像改成了不安全的地址")
	}
	return fmt.Errorf("镜像地址重定向到了其它网络")
}

func readLibraryResponse(dir, name, checksum string, get func() (*http.Response, error)) error {
	response, err := get()
	if err != nil {
		return libraryFetchError(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("镜像地址没有返回文件")
	}
	if response.ContentLength <= 0 {
		return fmt.Errorf("镜像没有声明大小")
	}
	if response.ContentLength > libraryUploadLimit {
		return fmt.Errorf("镜像超过大小限制")
	}
	if err := saveLibraryDownload(dir, name, response.Body, response.ContentLength, checksum, nil); err != nil {
		return err
	}
	return nil
}

func saveLibraryDownload(dir, name string, body io.Reader, expected int64, checksum string, deadline <-chan struct{}) error {
	return saveLibraryBodyChecksum(dir, name, body, libraryUploadLimit, expected, checksum, deadline)
}

func libraryFetchError(err error) error {
	message := err.Error()
	for _, known := range []string{"镜像地址重定向过多", "镜像地址重定向到了其它网络", "预置镜像改成了不安全的地址", "只允许拉取预置镜像", "镜像地址无效", "HTTP 只允许本机地址", "HTTPS 不接受本机或内网地址", "镜像地址只允许 HTTPS 或本机 HTTP", "无法解析镜像地址", "镜像下载超时", "镜像下载不完整"} {
		if strings.Contains(message, known) {
			return fmt.Errorf("%s", known)
		}
	}
	return fmt.Errorf("无法连接镜像地址")
}

func libraryChecksum(dir, name string) (string, error) {
	if !validLibraryName(name) {
		return "", fmt.Errorf("镜像名称无效")
	}
	path := filepath.Join(dir, name)
	if !validInstallISO(dir, path) && !validLibraryDisk(dir, path) {
		return "", fmt.Errorf("镜像不在镜像库中")
	}
	return librarySHA256(dir, name)
}

func listImportableDisks(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, entry := range entries {
		if entry.IsDir() || !validLibraryDisk(dir, filepath.Join(dir, entry.Name())) {
			continue
		}
		out = append(out, entry.Name())
	}
	return out, nil
}
