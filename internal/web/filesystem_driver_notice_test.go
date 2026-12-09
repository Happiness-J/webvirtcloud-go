package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutDriver(t *testing.T) {
	if filesystemsWithoutDriver(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutDriver(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><target dir="/mnt"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without a driver was marked")
	}
	if !filesystemsWithoutDriver(`<domain><devices><filesystem type="mount"><driver/></filesystem></devices></domain>`) {
		t.Fatal("driver without a type was not marked")
	}
	if !filesystemsWithoutDriver(`<domain><devices><filesystem type="mount"><driver type=""/></filesystem></devices></domain>`) {
		t.Fatal("blank driver type was not marked")
	}
	if !filesystemsWithoutDriver(`<domain><devices><filesystem type="mount"><driver type="  "/></filesystem></devices></domain>`) {
		t.Fatal("padded blank driver type was not marked")
	}
	if !filesystemsWithoutDriver(`<domain><devices><filesystem type="mount"><driver type="default"/></filesystem></devices></domain>`) {
		t.Fatal("unknown driver type was not marked")
	}
	for _, value := range []string{"path", "handle", "loop", "nbd", "virtiofs", " VirtioFS "} {
		if filesystemsWithoutDriver(`<domain><devices><filesystem type="mount"><driver type="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("known driver %q was marked", value)
		}
	}
	if !filesystemsWithoutDriver(`<domain><devices><filesystem type="mount"><driver type="path"/></filesystem><filesystem type="mount"><driver type="other"/></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an invalid driver was not marked")
	}
	if filesystemsWithoutDriver("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutDriver("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemDriver(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemDriver": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemdriver", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统驱动", "driver", "virtiofs", "不改文件系统", "data-tip", "没有写明文件系统类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemdriver", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "驱动已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
