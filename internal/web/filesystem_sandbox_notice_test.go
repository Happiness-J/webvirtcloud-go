package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutSandbox(t *testing.T) {
	if filesystemsWithoutSandbox(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutSandbox(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><target dmode="0755"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without sandbox was marked")
	}
	if filesystemsWithoutSandbox(`<domain><devices><filesystem type="mount"><target dir="/mnt" dmode="888"/></filesystem></devices></domain>`) {
		t.Fatal("invalid directory mode without sandbox was marked")
	}
	if filesystemsWithoutSandbox(`<domain><devices><filesystem><binary path="/usr/libexec/virtiofsd"/></filesystem></devices></domain>`) {
		t.Fatal("binary without sandbox was marked")
	}
	if !filesystemsWithoutSandbox(`<domain><devices><filesystem><binary><sandbox/></binary></filesystem></devices></domain>`) {
		t.Fatal("sandbox without mode was not marked")
	}
	if !filesystemsWithoutSandbox(`<domain><devices><filesystem><binary><sandbox mode=""/></binary></filesystem></devices></domain>`) {
		t.Fatal("blank sandbox mode was not marked")
	}
	if !filesystemsWithoutSandbox(`<domain><devices><filesystem><binary><sandbox mode="  "/></binary></filesystem></devices></domain>`) {
		t.Fatal("padded blank sandbox mode was not marked")
	}
	for _, value := range []string{"none", "default", "mount", "Namespace", "CHROOT"} {
		if !filesystemsWithoutSandbox(`<domain><devices><filesystem><binary path="/usr/libexec/virtiofsd"><sandbox mode="` + value + `"/></binary></filesystem></devices></domain>`) {
			t.Fatalf("unknown sandbox mode %q was not marked", value)
		}
	}
	for _, value := range []string{"namespace", "chroot", " namespace ", " chroot "} {
		if filesystemsWithoutSandbox(`<domain><devices><filesystem><binary><sandbox mode="` + value + `"/></binary><target dmode="888"/></filesystem></devices></domain>`) {
			t.Fatalf("known sandbox mode %q was marked", value)
		}
	}
	if !filesystemsWithoutSandbox(`<domain><devices><filesystem><binary><sandbox mode="namespace"/></binary></filesystem><filesystem><binary><sandbox mode="other"/></binary></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an unknown sandbox mode was not marked")
	}
	if filesystemsWithoutSandbox(`<domain><devices><filesystem><binary><sandbox mode="namespace"><cache mode="always"/></sandbox></binary></filesystem></devices></domain>`) {
		t.Fatal("known sandbox mode with nested cache was marked")
	}
	if filesystemsWithoutSandbox("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutSandbox("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemSandbox(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemSandbox": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemsandbox", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统沙箱", "sandbox", "namespace", "chroot", "不改文件系统", "data-tip", "没有写明文件系统目录权限"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemsandbox", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "沙箱模式已写成 namespace 或 chroot") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
