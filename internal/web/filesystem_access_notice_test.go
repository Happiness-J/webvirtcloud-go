package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutAccess(t *testing.T) {
	if filesystemsWithoutAccess(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if !filesystemsWithoutAccess(`<domain><devices><filesystem type="mount"><source dir="/srv/share"></source><target dir="/mnt/share"></target></filesystem></devices></domain>`) {
		t.Fatal("filesystem without an access mode was not marked")
	}
	if !filesystemsWithoutAccess(`<domain><devices><filesystem type="mount" accessmode="  "><target dir="/mnt/share"></target></filesystem></devices></domain>`) {
		t.Fatal("blank access mode was not marked")
	}
	if !filesystemsWithoutAccess(`<domain><devices><filesystem type="mount" accessmode="other"><target dir="/mnt/share"></target></filesystem></devices></domain>`) {
		t.Fatal("unknown access mode was not marked")
	}
	for _, mode := range []string{"passthrough", "mapped", "squash"} {
		if filesystemsWithoutAccess(`<domain><devices><filesystem type="mount" accessmode="` + mode + `"><target dir="/mnt/share"></target></filesystem></devices></domain>`) {
			t.Fatalf("%s was marked", mode)
		}
	}
	if !filesystemsWithoutAccess(`<domain><devices><filesystem type="mount" accessmode="mapped"><target dir="/mnt/share"></target></filesystem><filesystem type="bind"><target dir="/mnt/extra"></target></filesystem></devices></domain>`) {
		t.Fatal("one unset access mode among known modes was not marked")
	}
	if filesystemsWithoutAccess(`<domain><devices><filesystem accessmode="mapped"></filesystem></devices></domain>`) {
		t.Fatal("known access mode without a type was marked")
	}
	if filesystemsWithoutAccess("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if filesystemsWithoutAccess("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingFilesystemAccess(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemAccess": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemaccess", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统访问方式", "accessmode", "passthrough", "squash", "不改设备", "data-tip", "没有写明文件系统类型", "没有写明文件系统目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemaccess", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有文件系统，但没有把 accessmode") {
		t.Fatal("empty data rendered the missing notice")
	}
}
