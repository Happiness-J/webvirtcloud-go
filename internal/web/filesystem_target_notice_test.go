package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutTarget(t *testing.T) {
	if filesystemsWithoutTarget(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if !filesystemsWithoutTarget(`<domain><devices><filesystem type="mount"><source dir="/srv/share"></source></filesystem></devices></domain>`) {
		t.Fatal("filesystem without a target was not marked")
	}
	if !filesystemsWithoutTarget(`<domain><devices><filesystem type="mount"><target dir="  "></target></filesystem></devices></domain>`) {
		t.Fatal("blank target dir was not marked")
	}
	if filesystemsWithoutTarget(`<domain><devices><filesystem type="mount"><target dir="/mnt/share"></target></filesystem></devices></domain>`) {
		t.Fatal("filled target dir was marked")
	}
	if !filesystemsWithoutTarget(`<domain><devices><filesystem type="mount"><target dir="/mnt/share"></target></filesystem><filesystem type="bind"><source dir="/srv/share"></source></filesystem></devices></domain>`) {
		t.Fatal("one filesystem without a target was not marked")
	}
	if filesystemsWithoutTarget(`<domain><devices><filesystem type="  "><target dir="/mnt/share"></target></filesystem></devices></domain>`) {
		t.Fatal("missing type with a target was marked")
	}
	if filesystemsWithoutTarget(`<domain><memoryBacking><source type="memfd"></source></memoryBacking></domain>`) {
		t.Fatal("memory source without a filesystem was marked")
	}
	if filesystemsWithoutTarget("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if filesystemsWithoutTarget("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingFilesystemTarget(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemTarget": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemtarget", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统目标", "target", "dir", "不改设备", "data-tip", "没有写明文件系统类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemtarget", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有文件系统，但没有填写 target") {
		t.Fatal("empty data rendered the missing notice")
	}
}
