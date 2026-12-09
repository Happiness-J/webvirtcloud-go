package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutDriverFormat(t *testing.T) {
	if filesystemsWithoutDriverFormat(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutDriverFormat(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><target dir="share"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without a driver was marked")
	}
	if filesystemsWithoutDriverFormat(`<domain><devices><filesystem><driver queue="none"/></filesystem></devices></domain>`) {
		t.Fatal("invalid driver queue without format was marked")
	}
	if filesystemsWithoutDriverFormat(`<domain><devices><filesystem><driver type="virtiofs"/></filesystem></devices></domain>`) {
		t.Fatal("driver without format was marked")
	}
	if !filesystemsWithoutDriverFormat(`<domain><devices><filesystem><driver format=""/></filesystem></devices></domain>`) {
		t.Fatal("blank driver format was not marked")
	}
	if !filesystemsWithoutDriverFormat(`<domain><devices><filesystem><driver format="  "/></filesystem></devices></domain>`) {
		t.Fatal("padded blank driver format was not marked")
	}
	for _, value := range []string{"qcow3", "raw2", "ext4", "ntfs", "auto", "0"} {
		if !filesystemsWithoutDriverFormat(`<domain><devices><filesystem><driver queue="16" format="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("invalid driver format %q was not marked", value)
		}
	}
	for _, value := range []string{"raw", "dir", "bochs", "cloop", "cow", "dmg", "iso", "qcow", "Qcow2", "qed", "vmdk", "vpc", "vdi", "fat", "vhd", "ploop", "luks", " raw "} {
		if filesystemsWithoutDriverFormat(`<domain><devices><filesystem><driver queue="none" format="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("known driver format %q was marked", value)
		}
	}
	if !filesystemsWithoutDriverFormat(`<domain><devices><filesystem><driver format="raw"/></filesystem><filesystem><driver format="ext4"/></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an invalid driver format was not marked")
	}
	if filesystemsWithoutDriverFormat("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutDriverFormat("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemDriverFormat(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemDriverFormat": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemdriverformat", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统驱动格式", "driver", "format", "qcow2", "不改文件系统", "data-tip", "没有写明文件系统驱动队列"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemdriverformat", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "驱动格式已写成已知存储格式") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
