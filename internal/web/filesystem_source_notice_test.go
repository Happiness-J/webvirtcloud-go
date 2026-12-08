package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestFilesystemsWithoutSource(t *testing.T) {
	if filesystemsWithoutSource(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a filesystem was marked")
	}
	missing := filesystemsWithoutSource(`<domain><devices><filesystem type="mount" accessmode="mapped"><target dir="/mnt/share"></target></filesystem></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "/mnt/share" || missing[0].Kind != "mount" {
		t.Fatal("filesystem without a source was not marked")
	}
	blank := filesystemsWithoutSource(`<domain><devices><filesystem type="bind"><source dir="  " name="  "></source><target dir="/mnt/extra"></target></filesystem></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "/mnt/extra" || blank[0].Kind != "bind" {
		t.Fatal("blank source was not marked")
	}
	named := filesystemsWithoutSource(`<domain><devices><filesystem type="template"><source name="base"></source></filesystem></devices></domain>`)
	if named != nil {
		t.Fatal("named source was marked")
	}
	dir := filesystemsWithoutSource(`<domain><devices><filesystem type="mount"><source dir="/srv/share"></source></filesystem></devices></domain>`)
	if dir != nil {
		t.Fatal("directory source was marked")
	}
	mixed := filesystemsWithoutSource(`<domain><devices><filesystem type="mount"><source dir="/srv/share"></source><target dir="/mnt/share"></target></filesystem><filesystem type="ram"><target dir="/mnt/ram"></target></filesystem></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "/mnt/ram" || mixed[0].Kind != "ram" {
		t.Fatal("one unset source among named sources was not marked")
	}
	if filesystemsWithoutSource(`<domain><memoryBacking><source type="memfd"></source></memoryBacking></domain>`) != nil {
		t.Fatal("memory backing source was marked")
	}
	if filesystemsWithoutSource("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if filesystemsWithoutSource("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingFilesystemSource(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingFilesystemSources": []missingFilesystemSource{{Target: "/mnt/share", Kind: "mount"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemsource", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明文件系统来源", "source dir", "name", "不改设备", "data-tip", "没有写明文件系统目标", "/mnt/share", "mount", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingfilesystemsource", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些文件系统没有填写 source") {
		t.Fatal("empty data rendered the missing notice")
	}
}
