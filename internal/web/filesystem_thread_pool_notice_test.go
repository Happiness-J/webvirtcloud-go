package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutThreadPool(t *testing.T) {
	if filesystemsWithoutThreadPool(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutThreadPool(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><target dmode="0755"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without thread_pool was marked")
	}
	if filesystemsWithoutThreadPool(`<domain><devices><filesystem type="mount"><binary xattr="maybe"/></filesystem></devices></domain>`) {
		t.Fatal("invalid xattr without thread_pool was marked")
	}
	if filesystemsWithoutThreadPool(`<domain><devices><filesystem><binary path="/usr/libexec/virtiofsd"/></filesystem></devices></domain>`) {
		t.Fatal("binary without thread_pool was marked")
	}
	if filesystemsWithoutThreadPool(`<domain><devices><filesystem><binary><lock posix="maybe" flock="on"/></binary></filesystem></devices></domain>`) {
		t.Fatal("invalid lock without thread_pool was marked")
	}
	if !filesystemsWithoutThreadPool(`<domain><devices><filesystem><binary><thread_pool/></binary></filesystem></devices></domain>`) {
		t.Fatal("thread_pool without size was not marked")
	}
	if !filesystemsWithoutThreadPool(`<domain><devices><filesystem><binary><thread_pool size=""/></binary></filesystem></devices></domain>`) {
		t.Fatal("blank thread pool size was not marked")
	}
	if !filesystemsWithoutThreadPool(`<domain><devices><filesystem><binary><thread_pool size="  "/></binary></filesystem></devices></domain>`) {
		t.Fatal("padded blank thread pool size was not marked")
	}
	for _, value := range []string{"-1", "1.5", "1e3", "+8", "8GiB", "unlimited", "08"} {
		if !filesystemsWithoutThreadPool(`<domain><devices><filesystem><binary path="/usr/libexec/virtiofsd"><thread_pool size="` + value + `"/></binary></filesystem></devices></domain>`) {
			t.Fatalf("invalid thread pool size %q was not marked", value)
		}
	}
	for _, value := range []string{"0", "1", "64", " 16 "} {
		if filesystemsWithoutThreadPool(`<domain><devices><filesystem><binary xattr="maybe"><thread_pool size="` + value + `"/></binary></filesystem></devices></domain>`) {
			t.Fatalf("non-negative thread pool size %q was marked", value)
		}
	}
	if !filesystemsWithoutThreadPool(`<domain><devices><filesystem><binary><thread_pool size="16"/></binary></filesystem><filesystem><binary><thread_pool size="none"/></binary></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an invalid thread pool size was not marked")
	}
	if filesystemsWithoutThreadPool(`<domain><devices><filesystem><binary><thread_pool size="16"><lock posix="maybe" flock="off"/></thread_pool></binary></filesystem></devices></domain>`) {
		t.Fatal("known thread pool size with nested lock was marked")
	}
	if filesystemsWithoutThreadPool("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutThreadPool("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemThreadPool(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemThreadPool": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemthreadpool", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统线程池", "thread_pool", "size", "非负整数", "不改文件系统", "data-tip", "没有写明文件系统扩展属性"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemthreadpool", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "线程池 size 已写成非负整数") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
