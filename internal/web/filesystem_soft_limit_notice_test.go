package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutSoftLimit(t *testing.T) {
	if filesystemsWithoutSoftLimit(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutSoftLimit(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><target dmode="0755"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without space_soft_limit was marked")
	}
	if filesystemsWithoutSoftLimit(`<domain><devices><filesystem type="mount"><space_hard_limit>none</space_hard_limit></filesystem></devices></domain>`) {
		t.Fatal("invalid hard limit without space_soft_limit was marked")
	}
	if filesystemsWithoutSoftLimit(`<domain><devices><filesystem><space_hard_limit></space_hard_limit></filesystem></devices></domain>`) {
		t.Fatal("hard limit without soft limit was marked")
	}
	if !filesystemsWithoutSoftLimit(`<domain><devices><filesystem><space_soft_limit></space_soft_limit></filesystem></devices></domain>`) {
		t.Fatal("empty soft limit was not marked")
	}
	if !filesystemsWithoutSoftLimit(`<domain><devices><filesystem><space_soft_limit>  </space_soft_limit></filesystem></devices></domain>`) {
		t.Fatal("padded blank soft limit was not marked")
	}
	for _, value := range []string{"-1", "1.5", "1e3", "+8", "8GiB", "unlimited", "08"} {
		if !filesystemsWithoutSoftLimit(`<domain><devices><filesystem><space_soft_limit>` + value + `</space_soft_limit></filesystem></devices></domain>`) {
			t.Fatalf("invalid soft limit %q was not marked", value)
		}
	}
	for _, value := range []string{"0", "1", "1024", " 4096 "} {
		if filesystemsWithoutSoftLimit(`<domain><devices><filesystem><space_soft_limit unit="KiB">` + value + `</space_soft_limit><space_hard_limit>none</space_hard_limit></filesystem></devices></domain>`) {
			t.Fatalf("non-negative soft limit %q was marked", value)
		}
	}
	if !filesystemsWithoutSoftLimit(`<domain><devices><filesystem><space_soft_limit>1024</space_soft_limit></filesystem><filesystem><space_soft_limit>none</space_soft_limit></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an invalid soft limit was not marked")
	}
	if filesystemsWithoutSoftLimit("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutSoftLimit("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemSoftLimit(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemSoftLimit": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemsoftlimit", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统软限额", "space_soft_limit", "非负整数", "不改文件系统", "data-tip", "没有写明文件系统硬限额"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemsoftlimit", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "软限额已写成非负整数") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
