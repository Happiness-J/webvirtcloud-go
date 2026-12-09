package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutFileMode(t *testing.T) {
	if filesystemsWithoutFileMode(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutFileMode(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><target multidevs="default"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without fmode was marked")
	}
	if filesystemsWithoutFileMode(`<domain><devices><filesystem type="mount"><target dir="/mnt" multidevs="none"/></filesystem></devices></domain>`) {
		t.Fatal("invalid multi-device policy without fmode was marked")
	}
	if !filesystemsWithoutFileMode(`<domain><devices><filesystem type="mount"><target fmode=""/></filesystem></devices></domain>`) {
		t.Fatal("blank fmode was not marked")
	}
	if !filesystemsWithoutFileMode(`<domain><devices><filesystem type="mount"><target fmode="  "/></filesystem></devices></domain>`) {
		t.Fatal("padded blank fmode was not marked")
	}
	for _, value := range []string{"8", "12", "12345", "06448", "rwx", "0o644", "0644x"} {
		if !filesystemsWithoutFileMode(`<domain><devices><filesystem type="mount"><target fmode="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("invalid fmode %q was not marked", value)
		}
	}
	for _, value := range []string{"644", "0644", "755", "0755", " 644 ", " 0755 "} {
		if filesystemsWithoutFileMode(`<domain><devices><filesystem type="mount"><target multidevs="remap" fmode="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("octal fmode %q was marked", value)
		}
	}
	if !filesystemsWithoutFileMode(`<domain><devices><filesystem type="mount"><target fmode="0644"/></filesystem><filesystem type="mount"><target fmode="888"/></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an invalid fmode was not marked")
	}
	if filesystemsWithoutFileMode("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutFileMode("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemFileMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemFileMode": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemfilemode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统文件权限", "fmode", "三位到四位八进制", "不改文件系统", "data-tip", "没有写明文件系统多设备策略"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemfilemode", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "文件权限已写成三位到四位八进制") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
