package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestPstoresWithoutAlias(t *testing.T) {
	if pstoresWithoutAlias(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without pstore was marked")
	}
	if pstoresWithoutAlias(`<domain><devices><pstore backend="acpi-erst"></pstore></devices></domain>`) {
		t.Fatal("omitted alias was marked")
	}
	for _, name := range []string{"ps1", "ps_1", "ps-1", "ps.1", "A.b_C-9"} {
		if pstoresWithoutAlias(`<domain><devices><pstore backend="acpi-erst"><alias name="` + name + `"></alias></pstore></devices></domain>`) {
			t.Fatalf("usable alias %q was marked", name)
		}
	}
	if !pstoresWithoutAlias(`<domain><devices><pstore backend="acpi-erst"><alias name=""></alias></pstore></devices></domain>`) {
		t.Fatal("blank alias was not marked")
	}
	if !pstoresWithoutAlias(`<domain><devices><pstore backend="memory"><alias name="  "></alias></pstore></devices></domain>`) {
		t.Fatal("spaced alias was not marked")
	}
	if !pstoresWithoutAlias(`<domain><devices><pstore><alias name="ps/1"></alias></pstore></devices></domain>`) {
		t.Fatal("slash alias was not marked")
	}
	if !pstoresWithoutAlias(`<domain><devices><pstore backend="acpi-erst"><alias name="ps 1"></alias></pstore></devices></domain>`) {
		t.Fatal("space alias was not marked")
	}
	if !pstoresWithoutAlias(`<domain><devices><pstore backend="acpi-erst"><alias></alias></pstore></devices></domain>`) {
		t.Fatal("missing name was not marked")
	}
	if !pstoresWithoutAlias(`<domain><devices><pstore><alias name=""></alias></pstore></devices></domain>`) {
		t.Fatal("unnamed pstore was not marked")
	}
	if !pstoresWithoutAlias(`<domain><devices><pstore backend="acpi-erst"><alias name="ps1"></alias></pstore><pstore backend="memory"><alias name=""></alias></pstore><pstore backend="acpi-erst"></pstore></devices></domain>`) {
		t.Fatal("mixed stores were not marked")
	}
	if pstoresWithoutAlias(`<domain><devices><pstore backend="acpi-erst"><size><alias name=""></alias></size></pstore></devices></domain>`) {
		t.Fatal("nested alias was treated as the pstore alias")
	}
	if pstoresWithoutAlias(`<domain><devices><rng model="virtio"><alias name=""></alias></rng></devices></domain>`) {
		t.Fatal("rng was marked as a pstore")
	}
	if pstoresWithoutAlias(`<domain><pstore backend="acpi-erst"><alias name=""></alias></pstore></domain>`) {
		t.Fatal("pstore outside devices was marked")
	}
	if pstoresWithoutAlias("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if pstoresWithoutAlias("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingPstoreAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingPstoreAlias": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpstorealias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明持久存储别名", "alias", "不改持久存储", "data-tip", "没有写明持久存储后端"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, `name="`) {
		t.Fatal("notice rendered an alias value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpstorealias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些持久存储已填写 alias") || strings.Contains(rendered.String(), "已填写 alias，但 name 为空") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "持久存储别名已由字母、数字、下划线、连字符或点组成") {
		t.Fatal("empty state did not explain a usable alias")
	}
}
