package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutDriverATS(t *testing.T) {
	if filesystemsWithoutDriverATS(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutDriverATS(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><target dir="share"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without a driver was marked")
	}
	if filesystemsWithoutDriverATS(`<domain><devices><filesystem><driver iommu="maybe"/></filesystem></devices></domain>`) {
		t.Fatal("invalid driver iommu without ats was marked")
	}
	if filesystemsWithoutDriverATS(`<domain><devices><filesystem><driver type="virtiofs"/></filesystem></devices></domain>`) {
		t.Fatal("driver without ats was marked")
	}
	if !filesystemsWithoutDriverATS(`<domain><devices><filesystem><driver ats=""/></filesystem></devices></domain>`) {
		t.Fatal("blank driver ats was not marked")
	}
	if !filesystemsWithoutDriverATS(`<domain><devices><filesystem><driver ats="  "/></filesystem></devices></domain>`) {
		t.Fatal("padded blank driver ats was not marked")
	}
	for _, value := range []string{"yes", "no", "true", "false", "1", "0", "auto", "maybe"} {
		if !filesystemsWithoutDriverATS(`<domain><devices><filesystem><driver iommu="on" ats="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("invalid driver ats %q was not marked", value)
		}
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if filesystemsWithoutDriverATS(`<domain><devices><filesystem><driver iommu="maybe" ats="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("known driver ats %q was marked", value)
		}
	}
	if !filesystemsWithoutDriverATS(`<domain><devices><filesystem><driver ats="on"/></filesystem><filesystem><driver ats="maybe"/></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an invalid driver ats was not marked")
	}
	if filesystemsWithoutDriverATS("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutDriverATS("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemDriverATS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemDriverATS": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemdriverats", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统驱动地址转换", "driver", "ats", "on", "off", "不改文件系统", "data-tip", "没有写明文件系统驱动 IOMMU"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemdriverats", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "驱动地址转换已写成 on 或 off") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
