package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithoutStartupPolicy(t *testing.T) {
	if hostdevsWithoutStartupPolicy(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithoutStartupPolicy(`<domain><devices><hostdev mode="subsystem" type="pci" managed="yes"></hostdev></devices></domain>`) {
		t.Fatal("omitted startupPolicy was marked")
	}
	if !hostdevsWithoutStartupPolicy(`<domain><devices><hostdev type="usb" startupPolicy=""></hostdev></devices></domain>`) {
		t.Fatal("blank startupPolicy was not marked")
	}
	if !hostdevsWithoutStartupPolicy(`<domain><devices><hostdev type="pci" startupPolicy="  "></hostdev></devices></domain>`) {
		t.Fatal("padded blank startupPolicy was not marked")
	}
	for _, value := range []string{"required", "yes", "maybe"} {
		if !hostdevsWithoutStartupPolicy(`<domain><devices><hostdev type="pci" startupPolicy="` + value + `"></hostdev></devices></domain>`) {
			t.Fatalf("startupPolicy %q was not marked", value)
		}
	}
	for _, value := range []string{"mandatory", "requisite", "optional", " Optional "} {
		if hostdevsWithoutStartupPolicy(`<domain><devices><hostdev type="usb" startupPolicy="` + value + `"></hostdev></devices></domain>`) {
			t.Fatalf("known startupPolicy %q was marked", value)
		}
	}
	if !hostdevsWithoutStartupPolicy(`<domain><devices><hostdev type="pci" startupPolicy="mandatory"></hostdev><hostdev type="usb" startupPolicy="other"></hostdev></devices></domain>`) {
		t.Fatal("a second device with an invalid startupPolicy was not marked")
	}
	if hostdevsWithoutStartupPolicy("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithoutStartupPolicy("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevStartup(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevStartup": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevstartup", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备启动策略", "startupPolicy", "mandatory", "optional", "不改设备", "data-tip", "没有写明直通设备托管"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevstartup", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "启动策略已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
