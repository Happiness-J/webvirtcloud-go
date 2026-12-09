package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutHardLimit(t *testing.T) {
	if filesystemsWithoutHardLimit(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutHardLimit(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><target dmode="0755"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without space_hard_limit was marked")
	}
	if filesystemsWithoutHardLimit(`<domain><devices><filesystem type="mount"><target dmode="888"/></filesystem></devices></domain>`) {
		t.Fatal("invalid directory mode without space_hard_limit was marked")
	}
	if filesystemsWithoutHardLimit(`<domain><devices><filesystem><space_soft_limit></space_soft_limit></filesystem></devices></domain>`) {
		t.Fatal("soft limit without hard limit was marked")
	}
	if !filesystemsWithoutHardLimit(`<domain><devices><filesystem><space_hard_limit></space_hard_limit></filesystem></devices></domain>`) {
		t.Fatal("empty hard limit was not marked")
	}
	if !filesystemsWithoutHardLimit(`<domain><devices><filesystem><space_hard_limit>  </space_hard_limit></filesystem></devices></domain>`) {
		t.Fatal("padded blank hard limit was not marked")
	}
	for _, value := range []string{"-1", "1.5", "1e3", "+8", "8GiB", "unlimited", "08"} {
		if !filesystemsWithoutHardLimit(`<domain><devices><filesystem><space_hard_limit>` + value + `</space_hard_limit></filesystem></devices></domain>`) {
			t.Fatalf("invalid hard limit %q was not marked", value)
		}
	}
	for _, value := range []string{"0", "1", "1024", " 4096 "} {
		if filesystemsWithoutHardLimit(`<domain><devices><filesystem><space_hard_limit unit="KiB">` + value + `</space_hard_limit><target dmode="888"/></filesystem></devices></domain>`) {
			t.Fatalf("non-negative hard limit %q was marked", value)
		}
	}
	if !filesystemsWithoutHardLimit(`<domain><devices><filesystem><space_hard_limit>1024</space_hard_limit></filesystem><filesystem><space_hard_limit>none</space_hard_limit></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an invalid hard limit was not marked")
	}
	if filesystemsWithoutHardLimit("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutHardLimit("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemHardLimit(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemHardLimit": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemhardlimit", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统硬限额", "space_hard_limit", "非负整数", "不改文件系统", "data-tip", "没有写明文件系统目录权限"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemhardlimit", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "硬限额已写成非负整数") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
