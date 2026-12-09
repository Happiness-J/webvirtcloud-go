package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutMultidevs(t *testing.T) {
	if filesystemsWithoutMultidevs(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutMultidevs(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><driver wrpolicy="immediate"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without a target was marked")
	}
	if filesystemsWithoutMultidevs(`<domain><devices><filesystem type="mount"><target dir="/mnt"/></filesystem></devices></domain>`) {
		t.Fatal("target without multidevs was marked")
	}
	if filesystemsWithoutMultidevs(`<domain><devices><filesystem type="mount"><target dir="/mnt"/><driver wrpolicy="none"/></filesystem></devices></domain>`) {
		t.Fatal("invalid write policy without multidevs was marked")
	}
	if !filesystemsWithoutMultidevs(`<domain><devices><filesystem type="mount"><target multidevs=""/></filesystem></devices></domain>`) {
		t.Fatal("blank multidevs was not marked")
	}
	if !filesystemsWithoutMultidevs(`<domain><devices><filesystem type="mount"><target multidevs="  "/></filesystem></devices></domain>`) {
		t.Fatal("padded blank multidevs was not marked")
	}
	if !filesystemsWithoutMultidevs(`<domain><devices><filesystem type="mount"><target multidevs="passthrough"/></filesystem></devices></domain>`) {
		t.Fatal("unknown multidevs was not marked")
	}
	for _, value := range []string{"default", "remap", "forbid", "warn", " Default ", "REMAP", "Forbid", "WARN"} {
		if filesystemsWithoutMultidevs(`<domain><devices><filesystem type="mount"><driver wrpolicy="immediate"/><target dir="/mnt" multidevs="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("known multidevs %q was marked", value)
		}
	}
	if !filesystemsWithoutMultidevs(`<domain><devices><filesystem type="mount"><target multidevs="default"/></filesystem><filesystem type="mount"><target multidevs="none"/></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an invalid multidevs was not marked")
	}
	if filesystemsWithoutMultidevs("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutMultidevs("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemMultidevs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemMultidevs": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemmultidevs", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统多设备策略", "multidevs", "default", "remap", "forbid", "warn", "不改文件系统", "data-tip", "没有写明文件系统写策略"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemmultidevs", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "多设备策略已写成 default、remap、forbid 或 warn") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
