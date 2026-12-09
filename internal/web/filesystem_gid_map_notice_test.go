package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutGidMap(t *testing.T) {
	if filesystemsWithoutGidMap(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutGidMap(`<domain><devices><filesystem type="mount"><target dir="share"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without an idmap was marked")
	}
	if filesystemsWithoutGidMap(`<domain><devices><filesystem type="mount"><idmap><uid start="0" target="1000" count="10"/></idmap></filesystem></devices></domain>`) {
		t.Fatal("filesystem without a gid element was marked")
	}
	if filesystemsWithoutGidMap(`<domain><devices><emulator>/usr/bin/virtiofsd</emulator></devices></domain>`) {
		t.Fatal("domain emulator was marked")
	}
	if !filesystemsWithoutGidMap(`<domain><devices><filesystem><idmap><gid/></idmap></filesystem></devices></domain>`) {
		t.Fatal("gid without start, target, and count was not marked")
	}
	if !filesystemsWithoutGidMap(`<domain><devices><filesystem><idmap><gid start="" target="0" count="1"/></idmap></filesystem></devices></domain>`) {
		t.Fatal("blank start was not marked")
	}
	if !filesystemsWithoutGidMap(`<domain><devices><filesystem><idmap><gid start="  " target="0" count="1"/></idmap></filesystem></devices></domain>`) {
		t.Fatal("padded blank start was not marked")
	}
	for _, value := range []string{"-1", "1.5", "1e2", "+1", "0x10", "one"} {
		if !filesystemsWithoutGidMap(`<domain><devices><filesystem type="mount"><binary path="/usr/libexec/virtiofsd"/><idmap><gid start="` + value + `" target="1000" count="65536"/></idmap></filesystem></devices></domain>`) {
			t.Fatalf("invalid start %q was not marked", value)
		}
		if !filesystemsWithoutGidMap(`<domain><devices><filesystem><idmap><gid start="0" target="` + value + `" count="1"/></idmap></filesystem></devices></domain>`) {
			t.Fatalf("invalid target %q was not marked", value)
		}
		if !filesystemsWithoutGidMap(`<domain><devices><filesystem><idmap><gid start="0" target="0" count="` + value + `"/></idmap></filesystem></devices></domain>`) {
			t.Fatalf("invalid count %q was not marked", value)
		}
	}
	for _, value := range []string{"0", "1000", "65536", " 42 "} {
		if filesystemsWithoutGidMap(`<domain><devices><filesystem><idmap><gid start="` + value + `" target="` + value + `" count="` + value + `"/></idmap></filesystem></devices></domain>`) {
			t.Fatalf("non-negative integer mapping %q was marked", value)
		}
	}
	if !filesystemsWithoutGidMap(`<domain><devices><filesystem><idmap><gid start="0" target="1000" count="10"/></idmap></filesystem><filesystem><idmap><gid start="0" target="" count="10"/></idmap></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with a blank target was not marked")
	}
	if filesystemsWithoutGidMap(`<domain><devices><filesystem><idmap><uid start="" target="0" count="1"/></idmap></filesystem></devices></domain>`) {
		t.Fatal("uid mapping without a gid element was marked")
	}
	if filesystemsWithoutGidMap(`<domain><idmap><gid start="" target="0" count="1"/></idmap></domain>`) {
		t.Fatal("domain idmap outside a filesystem was marked")
	}
	if filesystemsWithoutGidMap("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutGidMap("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemGidMap(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemGidMap": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemgidmap", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统组映射", "idmap gid", "非负整数", "不改文件系统", "data-tip", "没有写明文件系统用户映射"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemgidmap", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "组映射的 start、target 和 count 都已写成非负整数") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
