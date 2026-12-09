package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutUsageUnit(t *testing.T) {
	if filesystemsWithoutUsageUnit(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a filesystem was marked")
	}
	if filesystemsWithoutUsageUnit(`<domain><devices><filesystem type="mount"><target dir="share"/></filesystem></devices></domain>`) {
		t.Fatal("filesystem without a source was marked")
	}
	if filesystemsWithoutUsageUnit(`<domain><devices><filesystem type="mount"><source dir="/srv/share" file="share.img" name="base" unit="pages"/></filesystem></devices></domain>`) {
		t.Fatal("source without a usage attribute was marked")
	}
	if filesystemsWithoutUsageUnit(`<domain><devices><memory model="dimm"><source><pages/><usage unit="pages">4</usage></source></memory></devices></domain>`) {
		t.Fatal("memory device usage was marked")
	}
	if !filesystemsWithoutUsageUnit(`<domain><devices><filesystem><source usage="1024"/></filesystem></devices></domain>`) {
		t.Fatal("usage without a unit was not marked")
	}
	if !filesystemsWithoutUsageUnit(`<domain><devices><filesystem><source usage="1024" unit=""/></filesystem></devices></domain>`) {
		t.Fatal("blank usage unit was not marked")
	}
	if !filesystemsWithoutUsageUnit(`<domain><devices><filesystem><source usage="1024" unit="  "/></filesystem></devices></domain>`) {
		t.Fatal("padded blank usage unit was not marked")
	}
	for _, value := range []string{"pages", "byte", "kibibytes", "Mi", "0"} {
		if !filesystemsWithoutUsageUnit(`<domain><devices><filesystem type="ram"><source dir="/srv/share" usage="1024" unit="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("unknown usage unit %q was not marked", value)
		}
	}
	for _, value := range []string{"b", "bytes", "K", "KB", "KiB", "M", "MB", "MiB", "G", "GB", "GiB", "T", "TB", "TiB", "P", "PB", "PiB", "E", "EB", "EiB", " mib "} {
		if filesystemsWithoutUsageUnit(`<domain><devices><filesystem><source name="base" usage="1024" unit="` + value + `"/></filesystem></devices></domain>`) {
			t.Fatalf("known usage unit %q was marked", value)
		}
	}
	if !filesystemsWithoutUsageUnit(`<domain><devices><filesystem><source usage="1024" unit="MiB"/></filesystem><filesystem><source usage="1" unit="pages"/></filesystem></devices></domain>`) {
		t.Fatal("a second filesystem with an unknown usage unit was not marked")
	}
	if filesystemsWithoutUsageUnit(`<domain><memoryBacking><source type="file" usage="1024" unit="pages"/></memoryBacking></domain>`) {
		t.Fatal("memory backing source was marked")
	}
	if filesystemsWithoutUsageUnit("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if filesystemsWithoutUsageUnit("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingFilesystemUsageUnit(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemUsageUnit": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemusageunit", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统内存用量单位", "source usage", "kib", "eib", "不改文件系统", "data-tip", "没有写明文件系统来源"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemusageunit", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "内存用量单位已写成已知容量单位") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
