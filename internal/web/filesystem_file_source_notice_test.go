package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutFileSource(t *testing.T) {
	if filesystemsWithoutFileSource(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutFileSource(`<domain><devices><filesystem type="mount"><target dir="share"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without a source was marked")
	}
	if filesystemsWithoutFileSource(`<domain><devices><filesystem type="mount"><source dir="" name=""/><target dir="share"/></filesystem></devices></domain>`) {
		t.Fatal("blank directory source without file was marked")
	}
	if filesystemsWithoutFileSource(`<domain><devices><filesystem><source dir="/srv/share"/></filesystem></devices></domain>`) {
		t.Fatal("directory source without file was marked")
	}
	if !filesystemsWithoutFileSource(`<domain><devices><filesystem><source file=""/></filesystem></devices></domain>`) {
		t.Fatal("blank source file was not marked")
	}
	if !filesystemsWithoutFileSource(`<domain><devices><filesystem><source file="  "/></filesystem></devices></domain>`) {
		t.Fatal("padded blank source file was not marked")
	}
	for _, value := range []string{"share.img", "relative/share.img", "./share.img", "../share.img", "C:/share.img", "0"} {
		if !filesystemsWithoutFileSource(`<domain><devices><filesystem type="file"><source dir="/srv/share" file="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("non-absolute source file %q was not marked", value)
		}
	}
	for _, value := range []string{"/srv/share.img", "/share.img", " /var/lib/share.img "} {
		if filesystemsWithoutFileSource(`<domain><devices><filesystem><source name="base" file="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("absolute source file %q was marked", value)
		}
	}
	if !filesystemsWithoutFileSource(`<domain><devices><filesystem><source file="/srv/share.img"/></filesystem><filesystem><source file="share.img"/></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with a relative source file was not marked")
	}
	if filesystemsWithoutFileSource(`<domain><memoryBacking><source type="file" file="relative.img"/></memoryBacking></domain>`) {
		t.Fatal("memory backing file source was marked")
	}
	if filesystemsWithoutFileSource("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutFileSource("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemFileSource(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemFileSource": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemfilesource", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统文件来源", "source file", "绝对路径", "不改文件系统", "data-tip", "没有写明文件系统来源"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemfilesource", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "文件来源已写成以 / 开头的绝对路径") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
