package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithoutMode(t *testing.T) {
	if hostdevsWithoutMode(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	missing := hostdevsWithoutMode(`<domain><devices><hostdev type="pci"><driver name="vfio"></driver></hostdev></devices></domain>`)
	if len(missing) != 1 || missing[0].Type != "pci" {
		t.Fatal("host device without a mode was not marked")
	}
	blank := hostdevsWithoutMode(`<domain><devices><hostdev mode="  " type="usb"></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" {
		t.Fatal("blank mode was not marked")
	}
	other := hostdevsWithoutMode(`<domain><devices><hostdev mode="other" type="mdev"></hostdev></devices></domain>`)
	if len(other) != 1 || other[0].Type != "mdev" {
		t.Fatal("unknown mode was not marked")
	}
	unnamed := hostdevsWithoutMode(`<domain><devices><hostdev mode=""></hostdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatal("host device without a type was not marked")
	}
	for _, mode := range []string{"subsystem", "capabilities", " Subsystem "} {
		if hostdevsWithoutMode(`<domain><devices><hostdev mode="`+mode+`" type="pci"></hostdev></devices></domain>`) != nil {
			t.Fatalf("%s was marked", mode)
		}
	}
	mixed := hostdevsWithoutMode(`<domain><devices><hostdev mode="subsystem" type="pci"></hostdev><hostdev mode="other" type="usb"></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "usb" {
		t.Fatal("one unknown mode among known modes was not marked")
	}
	if hostdevsWithoutMode("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if hostdevsWithoutMode("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHostdevMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevModes": []missingHostdevMode{{Type: "pci"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevmode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备模式", "mode", "不改设备", "data-tip", "没有写明直通设备类型", "pci", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevmode", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备没有把 mode") {
		t.Fatal("empty data rendered the missing notice")
	}
}
