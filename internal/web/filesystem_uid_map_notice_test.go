package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutUidMap(t *testing.T) {
	if filesystemsWithoutUidMap(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutUidMap(`<domain><devices><filesystem type="mount"><target dir="share"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without an idmap was marked")
	}
	if filesystemsWithoutUidMap(`<domain><devices><filesystem type="mount"><idmap><gid start="0" target="1000" count="10"/></idmap></filesystem></devices></domain>`) {
		t.Fatal("filesystem without a uid element was marked")
	}
	if filesystemsWithoutUidMap(`<domain><devices><emulator>/usr/bin/virtiofsd</emulator></devices></domain>`) {
		t.Fatal("domain emulator was marked")
	}
	if !filesystemsWithoutUidMap(`<domain><devices><filesystem><idmap><uid/></idmap></filesystem></devices></domain>`) {
		t.Fatal("uid without start, target, and count was not marked")
	}
	if !filesystemsWithoutUidMap(`<domain><devices><filesystem><idmap><uid start="" target="0" count="1"/></idmap></filesystem></devices></domain>`) {
		t.Fatal("blank start was not marked")
	}
	if !filesystemsWithoutUidMap(`<domain><devices><filesystem><idmap><uid start="  " target="0" count="1"/></idmap></filesystem></devices></domain>`) {
		t.Fatal("padded blank start was not marked")
	}
	for _, value := range []string{"-1", "1.5", "1e2", "+1", "0x10", "one"} {
		if !filesystemsWithoutUidMap(`<domain><devices><filesystem type="mount"><binary path="/usr/libexec/virtiofsd"/><idmap><uid start="` + value + `" target="1000" count="65536"/></idmap></filesystem></devices></domain>`) {
			t.Fatalf("invalid start %q was not marked", value)
		}
		if !filesystemsWithoutUidMap(`<domain><devices><filesystem><idmap><uid start="0" target="` + value + `" count="1"/></idmap></filesystem></devices></domain>`) {
			t.Fatalf("invalid target %q was not marked", value)
		}
		if !filesystemsWithoutUidMap(`<domain><devices><filesystem><idmap><uid start="0" target="0" count="` + value + `"/></idmap></filesystem></devices></domain>`) {
			t.Fatalf("invalid count %q was not marked", value)
		}
	}
	for _, value := range []string{"0", "1000", "65536", " 42 "} {
		if filesystemsWithoutUidMap(`<domain><devices><filesystem><idmap><uid start="` + value + `" target="` + value + `" count="` + value + `"/></idmap></filesystem></devices></domain>`) {
			t.Fatalf("non-negative integer mapping %q was marked", value)
		}
	}
	if !filesystemsWithoutUidMap(`<domain><devices><filesystem><idmap><uid start="0" target="1000" count="10"/></idmap></filesystem><filesystem><idmap><uid start="0" target="" count="10"/></idmap></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with a blank target was not marked")
	}
	if filesystemsWithoutUidMap(`<domain><devices><filesystem><binary path="virtiofsd"/></filesystem></devices></domain>`) {
		t.Fatal("relative binary path without a uid element was marked")
	}
	if filesystemsWithoutUidMap(`<domain><idmap><uid start="" target="0" count="1"/></idmap></domain>`) {
		t.Fatal("domain idmap outside a filesystem was marked")
	}
	if filesystemsWithoutUidMap("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutUidMap("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemUidMap(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemUidMap": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemuidmap", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统用户映射", "idmap uid", "非负整数", "不改文件系统", "data-tip", "没有写明文件系统二进制路径"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemuidmap", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "用户映射的 start、target 和 count 都已写成非负整数") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
