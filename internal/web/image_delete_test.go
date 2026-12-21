package web

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDeleteLibraryImageRemovesOnlyNamedFile(t *testing.T) {
	dir := t.TempDir()
	name := "nightly-test.iso"
	if err := os.WriteFile(filepath.Join(dir, name), []byte("iso"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := deleteLibraryImage(dir, name, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
		t.Fatal("image still exists")
	}
	if err := deleteLibraryImage(dir, "../secret.iso", nil); err == nil {
		t.Fatal("path escape accepted")
	}
}

func TestDeleteLibraryImageKeepsReferencedFile(t *testing.T) {
	dir := t.TempDir()
	name := "installer.iso"
	if err := os.WriteFile(filepath.Join(dir, name), []byte("iso"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := deleteLibraryImage(dir, name, []string{"INSTALLER.ISO"}); err == nil || !strings.Contains(err.Error(), "仍被虚拟机使用") {
		t.Fatalf("referenced delete = %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
	if libraryImageReferenced("other.iso", []string{"installer.iso"}) {
		t.Fatal("unrelated name matched")
	}
}
