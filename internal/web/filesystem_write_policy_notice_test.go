package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutWritePolicy(t *testing.T) {
	if filesystemsWithoutWritePolicy(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutWritePolicy(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><target dir="/mnt"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without a driver was marked")
	}
	if filesystemsWithoutWritePolicy(`<domain><devices><filesystem type="mount"><driver type="virtiofs"/></filesystem></devices></domain>`) {
		t.Fatal("driver without wrpolicy was marked")
	}
	if filesystemsWithoutWritePolicy(`<domain><devices><filesystem type="mount"><driver type="default"/></filesystem></devices></domain>`) {
		t.Fatal("invalid driver type without wrpolicy was marked")
	}
	if !filesystemsWithoutWritePolicy(`<domain><devices><filesystem type="mount"><driver wrpolicy=""/></filesystem></devices></domain>`) {
		t.Fatal("blank wrpolicy was not marked")
	}
	if !filesystemsWithoutWritePolicy(`<domain><devices><filesystem type="mount"><driver wrpolicy="  "/></filesystem></devices></domain>`) {
		t.Fatal("padded blank wrpolicy was not marked")
	}
	if !filesystemsWithoutWritePolicy(`<domain><devices><filesystem type="mount"><driver wrpolicy="writethrough"/></filesystem></devices></domain>`) {
		t.Fatal("non-immediate wrpolicy was not marked")
	}
	for _, value := range []string{"immediate", " Immediate ", "IMMEDIATE"} {
		if filesystemsWithoutWritePolicy(`<domain><devices><filesystem type="mount"><driver type="path" wrpolicy="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("immediate wrpolicy %q was marked", value)
		}
	}
	if !filesystemsWithoutWritePolicy(`<domain><devices><filesystem type="mount"><driver wrpolicy="immediate"/></filesystem><filesystem type="mount"><driver wrpolicy="none"/></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an invalid wrpolicy was not marked")
	}
	if filesystemsWithoutWritePolicy("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutWritePolicy("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemWritePolicy(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemWritePolicy": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemwritepolicy", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统写策略", "wrpolicy", "immediate", "不改文件系统", "data-tip", "没有写明文件系统驱动"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemwritepolicy", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "写策略已写成 immediate") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
