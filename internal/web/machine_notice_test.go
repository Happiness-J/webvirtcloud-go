package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestLegacyMachineType(t *testing.T) {
	pc := legacyMachineType(`<domain><os><type arch="x86_64" machine="pc">hvm</type></os></domain>`)
	if pc == nil || pc.Machine != "pc" {
		t.Fatalf("pc = %#v", pc)
	}
	i440 := legacyMachineType(`<domain><os><type machine="pc-i440fx-8.2">hvm</type></os></domain>`)
	if i440 == nil || i440.Machine != "pc-i440fx-8.2" {
		t.Fatalf("i440fx = %#v", i440)
	}
	oldQ35 := legacyMachineType(`<domain><os><type machine="pc-q35-4.2">hvm</type></os></domain>`)
	if oldQ35 != nil {
		t.Fatalf("older q35 was marked: %#v", oldQ35)
	}
	if legacyMachineType(`<domain><os><type machine="q35">hvm</type></os></domain>`) != nil {
		t.Fatal("q35 was marked")
	}
	if legacyMachineType(`<domain><os><type machine=" PC-Q35-9.0 ">hvm</type></os></domain>`) != nil {
		t.Fatal("padded q35 was marked")
	}
	if legacyMachineType(`<domain><os><type arch="x86_64">hvm</type></os></domain>`) != nil {
		t.Fatal("missing machine was marked")
	}
	if legacyMachineType(`<domain><os></os></domain>`) != nil {
		t.Fatal("definition without a type was marked")
	}
	if legacyMachineType("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if legacyMachineType("  ") != nil {
		t.Fatal("empty definition was listed")
	}
}

func TestVMDetailRendersLegacyMachine(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"LegacyMachine": &machineNotice{Machine: "pc"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "legacymachine", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"机器类型仍是旧版", "pc", "不改机器类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "legacymachine", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "机器类型已是 q35") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
