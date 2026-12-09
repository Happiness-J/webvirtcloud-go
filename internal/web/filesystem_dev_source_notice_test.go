package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutDevSource(t *testing.T) {
	if filesystemsWithoutDevSource(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutDevSource(`<domain><devices><filesystem type="mount"><target dir="share"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without a source was marked")
	}
	if filesystemsWithoutDevSource(`<domain><devices><filesystem type="block"><source file="" dir="" name=""/><target dir="share"/></filesystem></devices></domain>`) {
		t.Fatal("blank file source without dev was marked")
	}
	if filesystemsWithoutDevSource(`<domain><devices><filesystem><source file="share.img" dir="/srv/share"/></filesystem></devices></domain>`) {
		t.Fatal("file or directory source without dev was marked")
	}
	if filesystemsWithoutDevSource(`<domain><devices><disk type="block"><source dev="sdb"/></disk></devices></domain>`) {
		t.Fatal("disk source device was marked")
	}
	if !filesystemsWithoutDevSource(`<domain><devices><filesystem><source dev=""/></filesystem></devices></domain>`) {
		t.Fatal("blank source device was not marked")
	}
	if !filesystemsWithoutDevSource(`<domain><devices><filesystem><source dev="  "/></filesystem></devices></domain>`) {
		t.Fatal("padded blank source device was not marked")
	}
	for _, value := range []string{"sdb", "dev/sdb", "./sdb", "../sdb", "C:/sdb", "0"} {
		if !filesystemsWithoutDevSource(`<domain><devices><filesystem type="block"><source file="/srv/share.img" dev="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("non-absolute source device %q was not marked", value)
		}
	}
	for _, value := range []string{"/dev/sdb", "/dev/disk/by-id/scsi-data", " /dev/mapper/share "} {
		if filesystemsWithoutDevSource(`<domain><devices><filesystem><source name="base" dev="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("absolute source device %q was marked", value)
		}
	}
	if !filesystemsWithoutDevSource(`<domain><devices><filesystem><source dev="/dev/sdb"/></filesystem><filesystem><source dev="sdb"/></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with a relative source device was not marked")
	}
	if filesystemsWithoutDevSource(`<domain><memoryBacking><source type="file" dev="sdb"/></memoryBacking></domain>`) {
		t.Fatal("memory backing source was marked")
	}
	if filesystemsWithoutDevSource("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutDevSource("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemDevSource(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemDevSource": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemdevsource", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统块设备来源", "source dev", "绝对路径", "不改文件系统", "data-tip", "没有写明文件系统来源", "没有写明文件系统文件来源"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemdevsource", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "块设备来源已写成以 / 开头的绝对路径") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
