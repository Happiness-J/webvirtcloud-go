package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutDirectoryMode(t *testing.T) {
	if filesystemsWithoutDirectoryMode(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutDirectoryMode(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><target fmode="0644"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without dmode was marked")
	}
	if filesystemsWithoutDirectoryMode(`<domain><devices><filesystem type="mount"><target dir="/mnt" fmode="888"/></filesystem></devices></domain>`) {
		t.Fatal("invalid file mode without dmode was marked")
	}
	if !filesystemsWithoutDirectoryMode(`<domain><devices><filesystem type="mount"><target dmode=""/></filesystem></devices></domain>`) {
		t.Fatal("blank dmode was not marked")
	}
	if !filesystemsWithoutDirectoryMode(`<domain><devices><filesystem type="mount"><target dmode="  "/></filesystem></devices></domain>`) {
		t.Fatal("padded blank dmode was not marked")
	}
	for _, value := range []string{"8", "12", "12345", "07558", "rwx", "0o755", "0755x"} {
		if !filesystemsWithoutDirectoryMode(`<domain><devices><filesystem type="mount"><target dmode="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("invalid dmode %q was not marked", value)
		}
	}
	for _, value := range []string{"755", "0755", "644", "0644", " 755 ", " 0755 "} {
		if filesystemsWithoutDirectoryMode(`<domain><devices><filesystem type="mount"><target fmode="888" dmode="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("octal dmode %q was marked", value)
		}
	}
	if !filesystemsWithoutDirectoryMode(`<domain><devices><filesystem type="mount"><target dmode="0755"/></filesystem><filesystem type="mount"><target dmode="888"/></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an invalid dmode was not marked")
	}
	if filesystemsWithoutDirectoryMode("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutDirectoryMode("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemDirectoryMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemDirectoryMode": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemdirectorymode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统目录权限", "dmode", "三位到四位八进制", "不改文件系统", "data-tip", "没有写明文件系统文件权限"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemdirectorymode", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "目录权限已写成三位到四位八进制") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
