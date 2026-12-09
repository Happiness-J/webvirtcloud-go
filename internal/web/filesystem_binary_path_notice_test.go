package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutBinaryPath(t *testing.T) {
	if filesystemsWithoutBinaryPath(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutBinaryPath(`<domain><devices><filesystem type="mount"><target dir="share"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without a binary was marked")
	}
	if filesystemsWithoutBinaryPath(`<domain><devices><filesystem type="mount"><binary xattr="on"><sandbox mode="maybe"/></binary></filesystem></devices></domain>`) {
		t.Fatal("binary without a path attribute was marked")
	}
	if filesystemsWithoutBinaryPath(`<domain><devices><emulator>/usr/bin/virtiofsd</emulator></devices></domain>`) {
		t.Fatal("domain emulator was marked")
	}
	if !filesystemsWithoutBinaryPath(`<domain><devices><filesystem><binary path=""/></filesystem></devices></domain>`) {
		t.Fatal("blank binary path was not marked")
	}
	if !filesystemsWithoutBinaryPath(`<domain><devices><filesystem><binary path="  "/></filesystem></devices></domain>`) {
		t.Fatal("padded blank binary path was not marked")
	}
	for _, value := range []string{"virtiofsd", "usr/libexec/virtiofsd", "./virtiofsd", "C:/virtiofsd"} {
		if !filesystemsWithoutBinaryPath(`<domain><devices><filesystem type="mount"><binary xattr="on" path="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("relative binary path %q was not marked", value)
		}
	}
	for _, value := range []string{"/usr/libexec/virtiofsd", "/usr/lib/qemu/virtiofsd", " /opt/virtiofsd "} {
		if filesystemsWithoutBinaryPath(`<domain><devices><filesystem><binary path="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("absolute binary path %q was marked", value)
		}
	}
	if !filesystemsWithoutBinaryPath(`<domain><devices><filesystem><binary path="/usr/libexec/virtiofsd"/></filesystem><filesystem><binary path="virtiofsd"/></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with a relative binary path was not marked")
	}
	if filesystemsWithoutBinaryPath(`<domain><devices><channel type="unix"><source path="share.sock"/></channel></devices></domain>`) {
		t.Fatal("channel source path was marked")
	}
	if filesystemsWithoutBinaryPath("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutBinaryPath("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemBinaryPath(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemBinaryPath": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystembinarypath", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统二进制路径", "binary path", "绝对路径", "不改文件系统", "data-tip", "没有写明文件系统沙箱"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystembinarypath", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "二进制路径已写成以 / 开头的绝对路径") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
