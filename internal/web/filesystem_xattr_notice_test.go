package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutXattr(t *testing.T) {
	if filesystemsWithoutXattr(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutXattr(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><target dmode="0755"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without binary was marked")
	}
	if filesystemsWithoutXattr(`<domain><devices><filesystem type="mount"><target dir="/mnt" dmode="888"/></filesystem></devices></domain>`) {
		t.Fatal("invalid directory mode without xattr was marked")
	}
	if filesystemsWithoutXattr(`<domain><devices><filesystem><binary path="/usr/libexec/virtiofsd"/></filesystem></devices></domain>`) {
		t.Fatal("binary without xattr was marked")
	}
	if filesystemsWithoutXattr(`<domain><devices><filesystem><binary path="/usr/libexec/virtiofsd"><sandbox mode="other"/></binary></filesystem></devices></domain>`) {
		t.Fatal("sandbox without xattr was marked")
	}
	if !filesystemsWithoutXattr(`<domain><devices><filesystem><binary xattr=""/></filesystem></devices></domain>`) {
		t.Fatal("blank xattr was not marked")
	}
	if !filesystemsWithoutXattr(`<domain><devices><filesystem><binary xattr="  "/></filesystem></devices></domain>`) {
		t.Fatal("padded blank xattr was not marked")
	}
	for _, value := range []string{"yes", "no", "true", "false", "1", "0", "On", "OFF", "enabled"} {
		if !filesystemsWithoutXattr(`<domain><devices><filesystem><binary path="/usr/libexec/virtiofsd" xattr="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("unknown xattr %q was not marked", value)
		}
	}
	for _, value := range []string{"on", "off", " on ", " off "} {
		if filesystemsWithoutXattr(`<domain><devices><filesystem><binary xattr="` + value + `"/><target dmode="888"/></filesystem></devices></domain>`) {
			t.Fatalf("known xattr %q was marked", value)
		}
	}
	if !filesystemsWithoutXattr(`<domain><devices><filesystem><binary xattr="on"/></filesystem><filesystem><binary xattr="maybe"/></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an unknown xattr was not marked")
	}
	if filesystemsWithoutXattr(`<domain><devices><filesystem><binary xattr="off"><cache mode="always"/></binary></filesystem></devices></domain>`) {
		t.Fatal("known xattr with nested cache was marked")
	}
	if filesystemsWithoutXattr("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutXattr("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemXattr(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemXattr": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemxattr", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统扩展属性", "xattr", "on", "off", "不改文件系统", "data-tip", "没有写明文件系统目录权限"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemxattr", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "扩展属性已写成 on 或 off") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
