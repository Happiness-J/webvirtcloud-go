package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutModel(t *testing.T) {
	if filesystemsWithoutModel(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutModel(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><target dmode="0755"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without model was marked")
	}
	if filesystemsWithoutModel(`<domain><devices><filesystem type="mount"><target dir="/mnt" dmode="888"/></filesystem></devices></domain>`) {
		t.Fatal("invalid directory mode without model was marked")
	}
	if !filesystemsWithoutModel(`<domain><devices><filesystem model=""/></filesystem></devices></domain>`) {
		t.Fatal("blank model was not marked")
	}
	if !filesystemsWithoutModel(`<domain><devices><filesystem model="  "/></filesystem></devices></domain>`) {
		t.Fatal("padded blank model was not marked")
	}
	for _, value := range []string{"virtiofs", "9p", "default", "VIRTIO"} {
		if !filesystemsWithoutModel(`<domain><devices><filesystem model="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("unknown model %q was not marked", value)
		}
	}
	for _, value := range []string{"virtio", "virtio-transitional", "virtio-non-transitional", " virtio ", " virtio-transitional "} {
		if filesystemsWithoutModel(`<domain><devices><filesystem model="` + value + `"><target dmode="888"/></filesystem></devices></domain>`) {
			t.Fatalf("known model %q was marked", value)
		}
	}
	if !filesystemsWithoutModel(`<domain><devices><filesystem model="virtio"/><filesystem model="other"/></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an unknown model was not marked")
	}
	if filesystemsWithoutModel("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutModel("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemModel": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemmodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统型号", "virtio-transitional", "virtio-non-transitional", "不改文件系统", "data-tip", "没有写明文件系统目录权限"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemmodel", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "型号已写成 virtio") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
