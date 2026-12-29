package web

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"webvirtcloud-go/internal/config"
	"webvirtcloud-go/internal/store"
)

func TestLibraryNames(t *testing.T) {
	if !validLibraryName("virtio-win.iso") || libraryCategory("virtio-win.iso") != "virtio" {
		t.Fatal("virtio image rejected")
	}
	if validLibraryName("../disk.qcow2") || validLibraryName("disk.img") {
		t.Fatal("unsafe image name accepted")
	}
	if !strings.Contains(libraryCategory("guest-agent.iso"), "guest-agent") {
		t.Fatal("guest agent category missing")
	}
}

func TestSaveLibraryUploadRemovesPartialFile(t *testing.T) {
	dir := t.TempDir()
	err := saveLibraryUpload(dir, "disk.qcow2", strings.NewReader("abcdef"), 3)
	if err == nil || !strings.Contains(err.Error(), "超过大小限制") {
		t.Fatalf("save error = %v", err)
	}
	if _, statErr := os.Stat(dir + "/disk.qcow2"); !os.IsNotExist(statErr) {
		t.Fatalf("partial upload remains: %v", statErr)
	}
	err = saveLibraryBody(dir, "short.iso", io.LimitReader(strings.NewReader("abcdef"), 3), 512, 6, nil)
	if err == nil || !strings.Contains(err.Error(), "不完整") {
		t.Fatalf("short download = %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "short.iso")); !os.IsNotExist(statErr) {
		t.Fatalf("short download remains: %v", statErr)
	}
}

func TestListLibraryImagesShowsSparseAllocation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "base.qcow2")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(8 << 20); err != nil {
		t.Fatal(err)
	}
	file.Close()
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("nope"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path, filepath.Join(dir, "link.iso")); err != nil {
		t.Fatal(err)
	}
	images, err := listLibraryImages(dir, "", "all")
	if err != nil {
		t.Fatal(err)
	}
	if len(images) != 1 || images[0].Name != "base.qcow2" || !images[0].Sparse {
		t.Fatalf("images = %+v", images)
	}
	if images[0].Size != "8.0 MiB" || images[0].Allocated != "0 B" {
		t.Fatalf("size=%s allocated=%s", images[0].Size, images[0].Allocated)
	}
	if !librarySparse(8<<20, 4096) || librarySparse(196616, 200704) || librarySparse(4096, 4096) {
		t.Fatal("sparse detection treated metadata overhead as a hole, or ignored a real hole")
	}
	if formatLibraryBytes(0) != "0 B" || formatLibraryBytes(512) != "512 B" {
		t.Fatal("library byte format changed")
	}
	if err := os.WriteFile(filepath.Join(dir, "../escape.iso"), []byte("x"), 0o644); err == nil {
		if validLibraryName("../escape.iso") || validLibraryName("a/b.iso") || validLibraryName(".hidden.iso") {
			t.Fatal("unsafe name accepted")
		}
	}
}

func TestLibraryChecksumRejectsTraversalAndReturnsDigest(t *testing.T) {
	dir := t.TempDir()
	body := []byte("iso-body")
	if err := os.WriteFile(filepath.Join(dir, "installer.iso"), body, 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	got, err := libraryChecksum(dir, "installer.iso")
	if err != nil || got != hex.EncodeToString(sum[:]) {
		t.Fatalf("checksum %s %v", got, err)
	}
	for _, name := range []string{"../installer.iso", "installer.iso/../../etc/passwd", "not-an-image.txt", "a/b.qcow2"} {
		if _, err := libraryChecksum(dir, name); err == nil {
			t.Fatal("accepted " + name)
		}
	}
}

func TestImageLibraryChecksumFlashShowsDigest(t *testing.T) {
	dir := t.TempDir()
	body := []byte("disk")
	if err := os.WriteFile(filepath.Join(dir, "disk.qcow2"), body, 0o644); err != nil {
		t.Fatal(err)
	}
	server := &Server{cfg: config.Config{ImageDir: dir}}
	form := url.Values{"_csrf": {"token"}, "name": {"disk.qcow2"}}
	request := httptest.NewRequest(http.MethodPost, "/images/checksum", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request = request.WithContext(context.WithValue(request.Context(), sessionKey{}, store.Session{User: store.User{Role: "operator"}, CSRFToken: "token"}))
	if err := request.ParseForm(); err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	server.imageLibraryChecksum(recorder, request)
	if recorder.Code != http.StatusSeeOther {
		t.Fatalf("status %d", recorder.Code)
	}
	location := recorder.Header().Get("Location")
	sum := sha256.Sum256(body)
	if !strings.Contains(location, hex.EncodeToString(sum[:])) || strings.Contains(location, "disk.qcow2") {
		t.Fatalf("location %s", location)
	}
}

func TestSaveLibraryUploadRejectsTraversal(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"../disk.qcow2", "..\\disk.qcow2", "nested/disk.qcow2", "disk.img", " disk.qcow2"} {
		err := saveLibraryUpload(dir, name, strings.NewReader("abc"), 1024)
		if err == nil {
			t.Fatal("accepted " + name)
		}
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("dir changed: %v %v", entries, err)
	}
}

func TestContentDispositionFileNameKeepsTraversal(t *testing.T) {
	header := map[string][]string{"Content-Disposition": {`form-data; name="file"; filename="../escape.iso"`}}
	if got := contentDispositionFileName(header); got != "../escape.iso" {
		t.Fatalf("filename = %q", got)
	}
	header = map[string][]string{"Content-Disposition": {`form-data; name="file"; filename="extra-r917.iso"`}}
	if got := contentDispositionFileName(header); got != "extra-r917.iso" || !validLibraryName(got) {
		t.Fatalf("plain filename = %q", got)
	}
	if _, _, err := mime.ParseMediaType("not a disposition"); err == nil && contentDispositionFileName(map[string][]string{"Content-Disposition": {"not a disposition"}}) != "" {
		t.Fatal("invalid disposition returned a name")
	}
}

func TestLibraryFetchTargetRejectsUnsafeAddresses(t *testing.T) {
	preset, err := libraryFetchTarget("virtio", "")
	if err != nil || !strings.HasPrefix(preset, "https://") {
		t.Fatalf("preset = %s %v", preset, err)
	}
	if _, err := libraryFetchTarget("", ""); err == nil || !strings.Contains(err.Error(), "只允许拉取预置镜像") {
		t.Fatalf("empty source = %v", err)
	}
	for _, raw := range []string{
		"ftp://example.com/guest.iso",
		"http://example.com/guest.iso",
		"http://192.168.1.20/guest.iso",
		"https://127.0.0.1/guest.iso",
		"https://user:secret@example.com/guest.iso",
		"not a url",
	} {
		if _, err := libraryFetchTarget("", raw); err == nil {
			t.Fatal("accepted " + raw)
		}
	}
	local, err := libraryFetchTarget("", "http://127.0.0.1:9/guest.iso")
	if err != nil || local != "http://127.0.0.1:9/guest.iso" {
		t.Fatalf("loopback http = %s %v", local, err)
	}
}

func TestDownloadLibraryKeepsFailureReasons(t *testing.T) {
	dir := t.TempDir()
	body := isoPrimaryVolume("iso-bytes")
	sum := sha256.Sum256(body)
	listener, err := net.Listen("tcp", "127.0.0.1:45959")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/guest.iso" {
			http.NotFound(w, r)
			return
		}
		switch r.URL.RawQuery {
		case "missing":
			http.NotFound(w, r)
		case "empty":
			w.Header().Set("Content-Length", "0")
			w.WriteHeader(http.StatusOK)
		case "unknown":
			w.Header().Set("Transfer-Encoding", "chunked")
			w.Header()["Content-Length"] = nil
			w.WriteHeader(http.StatusOK)
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
			w.Write(body)
		case "big":
			w.Header().Set("Content-Length", "9999999999")
			w.WriteHeader(http.StatusOK)
		case "redir":
			http.Redirect(w, r, "https://192.168.50.8/guest.iso", http.StatusFound)
		default:
			w.Header().Set("Content-Length", strconv.Itoa(len(body)))
			w.Write(body)
		}
	})}
	go server.Serve(listener)
	defer server.Close()
	if err := downloadLocalLibrary(dir, "guest.iso", hex.EncodeToString(sum[:])); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(filepath.Join(dir, "guest.iso"))
	if err != nil || !bytes.Equal(saved, body) {
		t.Fatalf("saved = %q %v", saved, err)
	}
	if err := downloadLocalLibrary(dir, "bad name.iso", ""); err == nil || !strings.Contains(err.Error(), "文件名") {
		t.Fatalf("name = %v", err)
	}
	if err := localFetchAllowed("http://127.0.0.1:45959/missing.iso"); err == nil || !strings.Contains(err.Error(), "固定地址") {
		t.Fatalf("path = %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "other.iso")); !os.IsNotExist(statErr) {
		t.Fatal("failed download left a file")
	}
	if err := downloadLocalLibrary(dir, "guest.iso", strings.Repeat("ab", 32)); err == nil || !strings.Contains(err.Error(), "SHA256") {
		t.Fatalf("checksum = %v", err)
	}
	if err := localFetchAllowed("http://127.0.0.1:1/guest.iso"); err == nil || !strings.Contains(err.Error(), "固定地址") {
		t.Fatalf("port = %v", err)
	}
	if err := localFetchAllowed("http://192.168.50.8:45959/guest.iso"); err == nil {
		t.Fatal("private host accepted")
	}
	before, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := readLibraryResponse(dir, "blank.iso", "", func() (*http.Response, error) {
		return http.Get("http://127.0.0.1:45959/guest.iso?empty")
	}); err == nil || !strings.Contains(err.Error(), "没有声明大小") {
		t.Fatalf("empty declared length = %v", err)
	}
	after, err := os.ReadDir(dir)
	if err != nil || len(after) != len(before) {
		t.Fatalf("empty download changed the library: before %d after %d %v", len(before), len(after), err)
	}
}

func TestPresetLibraryRejectsPlainHTTPDowngrade(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "http://fedorapeople.org/groups/virt/virtio-win.iso", nil)
	if err != nil {
		t.Fatal(err)
	}
	via, err := http.NewRequest(http.MethodGet, "https://fedorapeople.org/groups/virt/virtio-win/direct-downloads/stable-virtio/virtio-win.iso", nil)
	if err != nil {
		t.Fatal(err)
	}
	got := refusePresetRedirect(req, []*http.Request{via})
	if got == nil || !strings.Contains(got.Error(), "不安全") || strings.Contains(got.Error(), "其它网络") {
		t.Fatalf("preset downgrade = %v", got)
	}
	other, err := http.NewRequest(http.MethodGet, "https://192.0.2.50/guest.iso", nil)
	if err != nil {
		t.Fatal(err)
	}
	got = refusePresetRedirect(other, []*http.Request{via})
	if got == nil || !strings.Contains(got.Error(), "其它网络") {
		t.Fatalf("other network = %v", got)
	}
}

func TestImageUploadAllowsDeclaredLimit(t *testing.T) {
	dir := t.TempDir()
	payload := isoPrimaryVolume(strings.Repeat("A", 3<<20))
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "big.iso")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteField("_csrf", "token"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	server := &Server{cfg: config.Config{ImageDir: dir}, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	handler := server.maxBody(server.protect("operator", server.imageLibraryUpload))
	request := httptest.NewRequest(http.MethodPost, "/images/upload", bytes.NewReader(body.Bytes()))
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request = request.WithContext(withSession(request.Context(), store.Session{User: store.User{Role: "operator"}, CSRFToken: "token"}))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusSeeOther || recorder.Header().Get("Location") != "/images" {
		t.Fatalf("status %d location %s", recorder.Code, recorder.Header().Get("Location"))
	}
	got, err := os.ReadFile(filepath.Join(dir, "big.iso"))
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("saved %d %v", len(got), err)
	}
	over := io.MultiReader(bytes.NewReader(payload), bytes.NewReader([]byte("extra")))
	if err := saveLibraryUpload(dir, "bigger.iso", over, libraryUploadLimit); err != nil {
		t.Fatal(err)
	}
	huge := io.LimitReader(neverEnding('B'), libraryUploadLimit+1)
	err = saveLibraryUpload(dir, "huge.iso", huge, libraryUploadLimit)
	if err == nil || !strings.Contains(err.Error(), "超过大小限制") {
		t.Fatalf("limit = %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "huge.iso")); !os.IsNotExist(statErr) {
		t.Fatalf("over-limit file remains: %v", statErr)
	}
}

type neverEnding byte

func (b neverEnding) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = byte(b)
	}
	return len(p), nil
}

func isoPrimaryVolume(payload string) []byte {
	body := make([]byte, 0x8006+len(payload))
	copy(body[0x8001:], []byte("CD001"))
	copy(body[0x8006:], payload)
	return body
}

func TestSaveLibraryUploadRejectsEmptyISO(t *testing.T) {
	dir := t.TempDir()
	err := saveLibraryUpload(dir, "empty.iso", strings.NewReader(""), 1024)
	if err == nil || !strings.Contains(err.Error(), "空") || strings.Contains(err.Error(), "不符") {
		t.Fatalf("empty iso = %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "empty.iso")); !os.IsNotExist(statErr) {
		t.Fatalf("empty iso remains: %v", statErr)
	}
}

func TestSaveLibraryUploadRejectsMismatchedFormat(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name string
		body string
	}{
		{name: "notes.iso", body: "this is not an iso"},
		{name: "notes.qcow2", body: "this is not qcow"},
		{name: "notes.vmdk", body: "this is not vmdk"},
	}
	for _, tc := range cases {
		err := saveLibraryUpload(dir, tc.name, strings.NewReader(tc.body), 1024)
		if err == nil || !strings.Contains(err.Error(), "格式") {
			t.Fatalf("%s format = %v", tc.name, err)
		}
		if _, statErr := os.Stat(filepath.Join(dir, tc.name)); !os.IsNotExist(statErr) {
			t.Fatalf("%s remains: %v", tc.name, statErr)
		}
	}
	if err := saveLibraryUpload(dir, "disk.raw", strings.NewReader("raw-bytes"), 1024); err != nil {
		t.Fatal(err)
	}
	iso := isoPrimaryVolume("")
	if err := saveLibraryUpload(dir, "installer.iso", bytes.NewReader(iso), int64(len(iso))); err != nil {
		t.Fatal(err)
	}
	qcow := append([]byte("QFI\xfb"), bytes.Repeat([]byte{0}, 12)...)
	if err := saveLibraryUpload(dir, "disk.qcow2", bytes.NewReader(qcow), int64(len(qcow))); err != nil {
		t.Fatal(err)
	}
	if err := saveLibraryUpload(dir, "disk.vmdk", bytes.NewReader([]byte("KDMVrest")), 1024); err != nil {
		t.Fatal(err)
	}
}

func TestSaveLibraryUploadKeepsReferencedName(t *testing.T) {
	dir := t.TempDir()
	original := isoPrimaryVolume("original-iso")
	if err := os.WriteFile(filepath.Join(dir, "installer.iso"), original, 0o644); err != nil {
		t.Fatal(err)
	}
	err := saveLibraryUpload(dir, "installer.iso", bytes.NewReader(isoPrimaryVolume("replaced")), 1024*1024)
	if err == nil || !strings.Contains(err.Error(), "已存在") {
		t.Fatalf("overwrite = %v", err)
	}
	got, readErr := os.ReadFile(filepath.Join(dir, "installer.iso"))
	if readErr != nil || !bytes.Equal(got, original) {
		t.Fatalf("existing image changed: %q %v", got, readErr)
	}
	if err := saveLibraryUpload(dir, "fresh.iso", bytes.NewReader(isoPrimaryVolume("fresh")), 1024*1024); err != nil {
		t.Fatal(err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "fresh.iso")); statErr != nil {
		t.Fatal(statErr)
	}
}
