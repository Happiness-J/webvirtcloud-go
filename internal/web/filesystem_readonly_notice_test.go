package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutReadonly(t *testing.T) {
	if filesystemsWithoutReadonly(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutReadonly(`<domain><devices><filesystem type="mount" accessmode="mapped"><source dir="/share"/><target dir="/mnt"/></filesystem></devices></domain>`) {
		t.Fatal("omitted readonly was marked")
	}
	if !filesystemsWithoutReadonly(`<domain><devices><filesystem type="mount" readonly=""></filesystem></devices></domain>`) {
		t.Fatal("blank readonly was not marked")
	}
	if !filesystemsWithoutReadonly(`<domain><devices><filesystem type="mount" readonly="  "></filesystem></devices></domain>`) {
		t.Fatal("padded blank readonly was not marked")
	}
	if !filesystemsWithoutReadonly(`<domain><devices><filesystem type="mount" readonly="maybe"></filesystem></devices></domain>`) {
		t.Fatal("unknown readonly was not marked")
	}
	for _, value := range []string{"yes", "no", " Yes ", "NO"} {
		if filesystemsWithoutReadonly(`<domain><devices><filesystem type="mount" readonly="` + value + `"></filesystem></devices></domain>`) {
			t.Fatalf("known readonly %q was marked", value)
		}
	}
	if !filesystemsWithoutReadonly(`<domain><devices><filesystem type="mount" readonly="yes"></filesystem><filesystem type="bind" readonly="other"></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an invalid readonly was not marked")
	}
	if filesystemsWithoutReadonly("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutReadonly("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemReadonly(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemReadonly": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemreadonly", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统只读", "readonly", "yes", "no", "不改文件系统", "data-tip", "没有写明文件系统访问方式"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemreadonly", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "只读已写成 yes 或 no") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
