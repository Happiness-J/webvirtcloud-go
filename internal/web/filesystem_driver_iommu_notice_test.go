package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutDriverIOMMU(t *testing.T) {
	if filesystemsWithoutDriverIOMMU(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutDriverIOMMU(`<domain><devices><filesystem type="mount"><source dir="/srv/share"/><target dir="share"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without a driver was marked")
	}
	if filesystemsWithoutDriverIOMMU(`<domain><devices><filesystem><driver format="ext4"/></filesystem></devices></domain>`) {
		t.Fatal("invalid driver format without iommu was marked")
	}
	if filesystemsWithoutDriverIOMMU(`<domain><devices><filesystem><driver type="virtiofs"/></filesystem></devices></domain>`) {
		t.Fatal("driver without iommu was marked")
	}
	if !filesystemsWithoutDriverIOMMU(`<domain><devices><filesystem><driver iommu=""/></filesystem></devices></domain>`) {
		t.Fatal("blank driver iommu was not marked")
	}
	if !filesystemsWithoutDriverIOMMU(`<domain><devices><filesystem><driver iommu="  "/></filesystem></devices></domain>`) {
		t.Fatal("padded blank driver iommu was not marked")
	}
	for _, value := range []string{"yes", "no", "true", "false", "1", "0", "auto", "maybe"} {
		if !filesystemsWithoutDriverIOMMU(`<domain><devices><filesystem><driver format="qcow2" iommu="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("invalid driver iommu %q was not marked", value)
		}
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " off "} {
		if filesystemsWithoutDriverIOMMU(`<domain><devices><filesystem><driver format="ext4" iommu="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("known driver iommu %q was marked", value)
		}
	}
	if !filesystemsWithoutDriverIOMMU(`<domain><devices><filesystem><driver iommu="on"/></filesystem><filesystem><driver iommu="maybe"/></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an invalid driver iommu was not marked")
	}
	if filesystemsWithoutDriverIOMMU("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutDriverIOMMU("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemDriverIOMMU(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemDriverIOMMU": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemdriveriommu", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统驱动 IOMMU", "driver", "iommu", "on", "off", "不改文件系统", "data-tip", "没有写明文件系统驱动格式"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemdriveriommu", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "驱动 IOMMU 已写成 on 或 off") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
