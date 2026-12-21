package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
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
