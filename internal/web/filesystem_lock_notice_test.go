package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutLock(t *testing.T) {
	if filesystemsWithoutLock(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutLock(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><target dmode="0755"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without lock was marked")
	}
	if filesystemsWithoutLock(`<domain><devices><filesystem type="mount"><target dir="/mnt" dmode="888"/></filesystem></devices></domain>`) {
		t.Fatal("invalid directory mode without lock was marked")
	}
	if filesystemsWithoutLock(`<domain><devices><filesystem><binary path="/usr/libexec/virtiofsd" xattr="maybe"/></filesystem></devices></domain>`) {
		t.Fatal("invalid xattr without lock was marked")
	}
	if filesystemsWithoutLock(`<domain><devices><filesystem><binary path="/usr/libexec/virtiofsd"/></filesystem></devices></domain>`) {
		t.Fatal("binary without lock was marked")
	}
	if !filesystemsWithoutLock(`<domain><devices><filesystem><binary><lock/></binary></filesystem></devices></domain>`) {
		t.Fatal("lock without posix or flock was not marked")
	}
	if !filesystemsWithoutLock(`<domain><devices><filesystem><binary><lock posix="on"/></binary></filesystem></devices></domain>`) {
		t.Fatal("lock without flock was not marked")
	}
	if !filesystemsWithoutLock(`<domain><devices><filesystem><binary><lock flock="off"/></binary></filesystem></devices></domain>`) {
		t.Fatal("lock without posix was not marked")
	}
	if !filesystemsWithoutLock(`<domain><devices><filesystem><binary><lock posix="" flock="on"/></binary></filesystem></devices></domain>`) {
		t.Fatal("blank posix was not marked")
	}
	if !filesystemsWithoutLock(`<domain><devices><filesystem><binary><lock posix="  " flock="off"/></binary></filesystem></devices></domain>`) {
		t.Fatal("padded blank posix was not marked")
	}
	if !filesystemsWithoutLock(`<domain><devices><filesystem><binary><lock posix="on" flock=""/></binary></filesystem></devices></domain>`) {
		t.Fatal("blank flock was not marked")
	}
	for _, value := range []string{"auto", "never", "On", "yes", "none"} {
		if !filesystemsWithoutLock(`<domain><devices><filesystem><binary path="/usr/libexec/virtiofsd"><lock posix="` + value + `" flock="on"/></binary></filesystem></devices></domain>`) {
			t.Fatalf("unknown posix %q was not marked", value)
		}
		if !filesystemsWithoutLock(`<domain><devices><filesystem><binary path="/usr/libexec/virtiofsd"><lock posix="off" flock="` + value + `"/></binary></filesystem></devices></domain>`) {
			t.Fatalf("unknown flock %q was not marked", value)
		}
	}
	for _, posix := range []string{"on", "off", " on ", " off "} {
		for _, flock := range []string{"on", "off", " on ", " off "} {
			if filesystemsWithoutLock(`<domain><devices><filesystem><binary xattr="maybe"><lock posix="` + posix + `" flock="` + flock + `"/></binary></filesystem></devices></domain>`) {
				t.Fatalf("known lock posix %q flock %q was marked", posix, flock)
			}
		}
	}
	if !filesystemsWithoutLock(`<domain><devices><filesystem><binary><lock posix="on" flock="off"/></binary></filesystem><filesystem><binary><lock posix="maybe" flock="on"/></binary></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an invalid lock was not marked")
	}
	if filesystemsWithoutLock(`<domain><devices><filesystem><binary><lock posix="on" flock="off"><cache mode="other"/></lock></binary></filesystem></devices></domain>`) {
		t.Fatal("known lock with nested cache was marked")
	}
	if filesystemsWithoutLock("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutLock("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemLock(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemLock": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemlock", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统锁", "lock", "posix", "flock", "on", "off", "不改文件系统", "data-tip", "没有写明文件系统扩展属性"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemlock", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "文件锁的 posix 与 flock 已写成 on 或 off") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
