package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutType(t *testing.T) {
	if filesystemsWithoutType(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if !filesystemsWithoutType(`<domain><devices><filesystem><source dir="/srv/share"></source></filesystem></devices></domain>`) {
		t.Fatal("filesystem without a type was not marked")
	}
	if !filesystemsWithoutType(`<domain><devices><filesystem type="other"></filesystem></devices></domain>`) {
		t.Fatal("unknown type was not marked")
	}
	for _, kind := range []string{"file", "block", "mount", "bind", "template", "ram"} {
		if filesystemsWithoutType(`<domain><devices><filesystem type="` + kind + `"></filesystem></devices></domain>`) {
			t.Fatalf("%s was marked", kind)
		}
	}
	if !filesystemsWithoutType(`<domain><devices><filesystem type="mount"></filesystem><filesystem></filesystem></devices></domain>`) {
		t.Fatal("one filesystem without a type was not marked")
	}
	if filesystemsWithoutType(`<domain><memoryBacking><source type="memfd"></source></memoryBacking></domain>`) {
		t.Fatal("memory source without a filesystem was marked")
	}
	if filesystemsWithoutType("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if filesystemsWithoutType("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingFilesystemType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemtype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统类型", "filesystem", "type", "不改设备", "data-tip", "没有写明内存来源"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemtype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有文件系统") {
		t.Fatal("empty data rendered the missing notice")
	}
}
