package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutCache(t *testing.T) {
	if filesystemsWithoutCache(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutCache(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><target dmode="0755"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without cache was marked")
	}
	if filesystemsWithoutCache(`<domain><devices><filesystem type="mount"><target dir="/mnt" dmode="888"/></filesystem></devices></domain>`) {
		t.Fatal("invalid directory mode without cache was marked")
	}
	if filesystemsWithoutCache(`<domain><devices><filesystem><binary path="/usr/libexec/virtiofsd" xattr="maybe"/></filesystem></devices></domain>`) {
		t.Fatal("invalid xattr without cache was marked")
	}
	if filesystemsWithoutCache(`<domain><devices><filesystem><binary path="/usr/libexec/virtiofsd"/></filesystem></devices></domain>`) {
		t.Fatal("binary without cache was marked")
	}
	if !filesystemsWithoutCache(`<domain><devices><filesystem><binary><cache/></binary></filesystem></devices></domain>`) {
		t.Fatal("cache without mode was not marked")
	}
	if !filesystemsWithoutCache(`<domain><devices><filesystem><binary><cache mode=""/></binary></filesystem></devices></domain>`) {
		t.Fatal("blank cache mode was not marked")
	}
	if !filesystemsWithoutCache(`<domain><devices><filesystem><binary><cache mode="  "/></binary></filesystem></devices></domain>`) {
		t.Fatal("padded blank cache mode was not marked")
	}
	for _, value := range []string{"auto", "never", "None", "on", "always-none"} {
		if !filesystemsWithoutCache(`<domain><devices><filesystem><binary path="/usr/libexec/virtiofsd"><cache mode="` + value + `"/></binary></filesystem></devices></domain>`) {
			t.Fatalf("unknown cache mode %q was not marked", value)
		}
	}
	for _, value := range []string{"none", "always", " none ", " always "} {
		if filesystemsWithoutCache(`<domain><devices><filesystem><binary xattr="maybe"><cache mode="` + value + `"/></binary></filesystem></devices></domain>`) {
			t.Fatalf("known cache mode %q was marked", value)
		}
	}
	if !filesystemsWithoutCache(`<domain><devices><filesystem><binary><cache mode="none"/></binary></filesystem><filesystem><binary><cache mode="other"/></binary></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an invalid cache mode was not marked")
	}
	if filesystemsWithoutCache(`<domain><devices><filesystem><binary><cache mode="always"><lock posix="maybe"/></cache></binary></filesystem></devices></domain>`) {
		t.Fatal("known cache mode with nested lock was marked")
	}
	if filesystemsWithoutCache("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutCache("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemCache(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemCache": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemcache", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统缓存", "cache", "none", "always", "不改文件系统", "data-tip", "没有写明文件系统扩展属性"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemcache", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "缓存模式已写成 none 或 always") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
