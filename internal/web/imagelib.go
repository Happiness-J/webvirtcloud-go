package web

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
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

func saveLibraryUpload(dir, name string, body io.Reader, limit int64) error {
	if !validLibraryName(name) {
		return fmt.Errorf("文件名只允许字母、数字、点和短横线")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("镜像目录不可用")
	}
	defer root.Close()
	file, err := root.Create(name)
	if err != nil {
		return fmt.Errorf("无法保存镜像")
	}
	written, copyErr := io.Copy(file, io.LimitReader(body, limit+1))
	closeErr := file.Close()
	if copyErr != nil || closeErr != nil || written > limit {
		_ = root.Remove(name)
	}
	if copyErr != nil || closeErr != nil {
		return fmt.Errorf("保存镜像失败")
	}
	if written > limit {
		return fmt.Errorf("镜像超过大小限制")
	}
	return nil
}

func librarySources() map[string]string {
	return map[string]string{
		"virtio": "https://fedorapeople.org/groups/virt/virtio-win/direct-downloads/stable-virtio/virtio-win.iso",
	}
}

func fetchLibraryURL(dir, name, source, checksum string) error {
	rawURL, ok := librarySources()[source]
	if !ok || !validLibraryName(name) {
		return fmt.Errorf("只允许拉取预置镜像")
	}
	client := &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 3 {
			return fmt.Errorf("too many redirects")
		}
		if req.URL.Scheme != "https" {
			return fmt.Errorf("redirect left https")
		}
		return nil
	}}
	response, err := client.Get(rawURL)
	if err != nil {
		return fmt.Errorf("无法拉取镜像")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("无法拉取镜像")
	}
	if response.ContentLength < 0 || response.ContentLength > 512<<20 {
		return fmt.Errorf("镜像超过大小限制")
	}
	if err := saveLibraryUpload(dir, name, response.Body, 512<<20); err != nil {
		return err
	}
	if checksum != "" {
		sum, err := librarySHA256(dir, name)
		if err != nil || !strings.EqualFold(sum, checksum) {
			root, rootErr := os.OpenRoot(dir)
			if rootErr == nil {
				_ = root.Remove(name)
				_ = root.Close()
			}
			return fmt.Errorf("SHA256 校验失败")
		}
	}
	return nil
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
