package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutOpenFiles(t *testing.T) {
	if filesystemsWithoutOpenFiles(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutOpenFiles(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><target dmode="0755"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without openfiles was marked")
	}
	if filesystemsWithoutOpenFiles(`<domain><devices><filesystem type="mount"><binary xattr="maybe"/></filesystem></devices></domain>`) {
		t.Fatal("invalid xattr without openfiles was marked")
	}
	if filesystemsWithoutOpenFiles(`<domain><devices><filesystem><binary path="/usr/libexec/virtiofsd"/></filesystem></devices></domain>`) {
		t.Fatal("binary without openfiles was marked")
	}
	if filesystemsWithoutOpenFiles(`<domain><devices><filesystem><binary><thread_pool size="none"/></binary></filesystem></devices></domain>`) {
		t.Fatal("invalid thread pool without openfiles was marked")
	}
	if !filesystemsWithoutOpenFiles(`<domain><devices><filesystem><binary><openfiles/></binary></filesystem></devices></domain>`) {
		t.Fatal("openfiles without max was not marked")
	}
	if !filesystemsWithoutOpenFiles(`<domain><devices><filesystem><binary><openfiles max=""/></binary></filesystem></devices></domain>`) {
		t.Fatal("blank open file max was not marked")
	}
	if !filesystemsWithoutOpenFiles(`<domain><devices><filesystem><binary><openfiles max="  "/></binary></filesystem></devices></domain>`) {
		t.Fatal("padded blank open file max was not marked")
	}
	for _, value := range []string{"0", "-1", "1.5", "1e3", "+8", "8GiB", "unlimited", "08"} {
		if !filesystemsWithoutOpenFiles(`<domain><devices><filesystem><binary path="/usr/libexec/virtiofsd"><openfiles max="` + value + `"/></binary></filesystem></devices></domain>`) {
			t.Fatalf("invalid open file max %q was not marked", value)
		}
	}
	for _, value := range []string{"1", "64", " 16 "} {
		if filesystemsWithoutOpenFiles(`<domain><devices><filesystem><binary xattr="maybe"><openfiles max="` + value + `"/></binary></filesystem></devices></domain>`) {
			t.Fatalf("positive open file max %q was marked", value)
		}
	}
	if !filesystemsWithoutOpenFiles(`<domain><devices><filesystem><binary><openfiles max="16"/></binary></filesystem><filesystem><binary><openfiles max="none"/></binary></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an invalid open file max was not marked")
	}
	if filesystemsWithoutOpenFiles(`<domain><devices><filesystem><binary><openfiles max="16"><thread_pool size="none"/></openfiles></binary></filesystem></devices></domain>`) {
		t.Fatal("known open file max with nested thread pool was marked")
	}
	if filesystemsWithoutOpenFiles("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutOpenFiles("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemOpenFiles(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemOpenFiles": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemopenfiles", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统打开文件上限", "openfiles", "max", "正整数", "不改文件系统", "data-tip", "没有写明文件系统扩展属性"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemopenfiles", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "打开文件上限 max 已写成正整数") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
