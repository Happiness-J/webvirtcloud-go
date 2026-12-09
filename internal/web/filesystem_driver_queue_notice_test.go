package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutDriverQueue(t *testing.T) {
	if filesystemsWithoutDriverQueue(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutDriverQueue(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><target dir="share"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without a driver was marked")
	}
	if filesystemsWithoutDriverQueue(`<domain><devices><filesystem><driver type="maybe"/></filesystem></devices></domain>`) {
		t.Fatal("invalid driver type without queue was marked")
	}
	if filesystemsWithoutDriverQueue(`<domain><devices><filesystem><driver type="virtiofs"/></filesystem></devices></domain>`) {
		t.Fatal("driver without queue was marked")
	}
	if !filesystemsWithoutDriverQueue(`<domain><devices><filesystem><driver queue=""/></filesystem></devices></domain>`) {
		t.Fatal("blank driver queue was not marked")
	}
	if !filesystemsWithoutDriverQueue(`<domain><devices><filesystem><driver queue="  "/></filesystem></devices></domain>`) {
		t.Fatal("padded blank driver queue was not marked")
	}
	for _, value := range []string{"0", "-1", "1.5", "1e3", "+8", "8GiB", "unlimited", "08"} {
		if !filesystemsWithoutDriverQueue(`<domain><devices><filesystem><driver type="virtiofs" queue="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("invalid driver queue %q was not marked", value)
		}
	}
	for _, value := range []string{"1", "64", " 16 "} {
		if filesystemsWithoutDriverQueue(`<domain><devices><filesystem><driver type="maybe" queue="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("positive driver queue %q was marked", value)
		}
	}
	if !filesystemsWithoutDriverQueue(`<domain><devices><filesystem><driver queue="16"/></filesystem><filesystem><driver queue="none"/></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an invalid driver queue was not marked")
	}
	if filesystemsWithoutDriverQueue("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutDriverQueue("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemDriverQueue(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemDriverQueue": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemdriverqueue", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统驱动队列", "driver", "queue", "正整数", "不改文件系统", "data-tip", "没有写明文件系统驱动"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemdriverqueue", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "驱动队列已写成正整数") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
