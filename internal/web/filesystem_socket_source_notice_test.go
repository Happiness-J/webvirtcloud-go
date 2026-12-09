package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutSocketSource(t *testing.T) {
	if filesystemsWithoutSocketSource(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutSocketSource(`<domain><devices><filesystem type="mount"><target dir="share"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without a source was marked")
	}
	if filesystemsWithoutSocketSource(`<domain><devices><filesystem type="mount"><source file="" dir="" name="" dev=""/><target dir="share"/></filesystem></devices></domain>`) {
		t.Fatal("blank file or device source without socket was marked")
	}
	if filesystemsWithoutSocketSource(`<domain><devices><filesystem><source file="share.img" dir="/srv/share" dev="sdb"/></filesystem></devices></domain>`) {
		t.Fatal("file, directory, or device source without socket was marked")
	}
	if filesystemsWithoutSocketSource(`<domain><devices><channel type="unix"><source mode="bind" path="share.sock"/></channel></devices></domain>`) {
		t.Fatal("channel socket path was marked")
	}
	if !filesystemsWithoutSocketSource(`<domain><devices><filesystem><source socket=""/></filesystem></devices></domain>`) {
		t.Fatal("blank source socket was not marked")
	}
	if !filesystemsWithoutSocketSource(`<domain><devices><filesystem><source socket="  "/></filesystem></devices></domain>`) {
		t.Fatal("padded blank source socket was not marked")
	}
	for _, value := range []string{"share.sock", "run/share.sock", "./share.sock", "../share.sock", "C:/share.sock", "0"} {
		if !filesystemsWithoutSocketSource(`<domain><devices><filesystem type="mount"><source file="/srv/share.img" socket="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("non-absolute source socket %q was not marked", value)
		}
	}
	for _, value := range []string{"/run/share.sock", "/var/run/virtiofs/share.sock", " /run/virtiofsd.sock "} {
		if filesystemsWithoutSocketSource(`<domain><devices><filesystem><source name="base" socket="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("absolute source socket %q was marked", value)
		}
	}
	if !filesystemsWithoutSocketSource(`<domain><devices><filesystem><source socket="/run/share.sock"/></filesystem><filesystem><source socket="share.sock"/></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with a relative source socket was not marked")
	}
	if filesystemsWithoutSocketSource(`<domain><memoryBacking><source type="file" socket="share.sock"/></memoryBacking></domain>`) {
		t.Fatal("memory backing source was marked")
	}
	if filesystemsWithoutSocketSource("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutSocketSource("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemSocketSource(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemSocketSource": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemsocketsource", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统套接字来源", "source socket", "绝对路径", "不改文件系统", "data-tip", "没有写明文件系统来源", "没有写明文件系统文件来源", "没有写明文件系统块设备来源"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemsocketsource", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "套接字来源已写成以 / 开头的绝对路径") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
