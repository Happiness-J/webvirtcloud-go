package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidAddressType(t *testing.T) {
	if redirdevsWithInvalidAddressType(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidAddressType(`<domain><devices><redirdev type="spicevmc" bus="usb"></redirdev></devices></domain>`) != nil {
		t.Fatal("redirdev without an address element was marked")
	}
	if redirdevsWithInvalidAddressType(`<domain><devices><redirdev type="tcp" bus="usb"><acpi nodeset="0-1"></acpi></redirdev></devices></domain>`) != nil {
		t.Fatal("redirdev without an address was marked")
	}
	for _, value := range []string{"pci", "drive", "virtio-serial", "ccid", "usb", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned"} {
		if redirdevsWithInvalidAddressType(`<domain><devices><redirdev type="unix" bus="usb"><address type="`+value+`"></address></redirdev></devices></domain>`) != nil {
			t.Fatalf("known address type %q was marked", value)
		}
	}
	empty := redirdevsWithInvalidAddressType(`<domain><devices><redirdev type="spicevmc" bus="usb"><address type=""></address></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "spicevmc · usb" {
		t.Fatalf("empty type: %+v", empty)
	}
	blank := redirdevsWithInvalidAddressType(`<domain><devices><redirdev type="tcp"><address type="   "></address></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "tcp" {
		t.Fatalf("blank type: %+v", blank)
	}
	missingAttr := redirdevsWithInvalidAddressType(`<domain><devices><redirdev type="unix" bus="usb"><address bus="0" port="1"></address></redirdev></devices></domain>`)
	if len(missingAttr) != 1 || missingAttr[0].Label != "unix · usb" {
		t.Fatalf("omitted type attribute: %+v", missingAttr)
	}
	for _, value := range []string{"USB", "PCI", "mmio", "virtio", "other"} {
		got := redirdevsWithInvalidAddressType(`<domain><devices><redirdev type="spicevmc" bus="usb"><address type="` + value + `"></address></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "spicevmc · usb" {
			t.Fatalf("unknown address type %q: %+v", value, got)
		}
		if strings.Contains(got[0].Label, value) {
			t.Fatalf("label leaked address type %q", value)
		}
	}
	unnamed := redirdevsWithInvalidAddressType(`<domain><devices><redirdev><address></address></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("unnamed: %+v", unnamed)
	}
	mixed := redirdevsWithInvalidAddressType(`<domain><devices><redirdev type="spicevmc"><address type="usb"></address></redirdev><redirdev type="tcp" bus="usb"></redirdev><redirdev type="unix"><address type="other"></address></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one unknown type among devices: %+v", mixed)
	}
	if strings.Contains(mixed[0].Label, "other") {
		t.Fatal("mixed result leaked address type")
	}
	if redirdevsWithInvalidAddressType(`<domain><devices><hostdev mode="subsystem" type="usb"><address type="other"></address></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev address type was marked as a redirection device")
	}
	if redirdevsWithInvalidAddressType(`<domain><devices><redirdev type="tcp" bus="usb"><source><address type="other"></address></source></redirdev></devices></domain>`) != nil {
		t.Fatal("nested address was treated as the device address")
	}
	if redirdevsWithInvalidAddressType(`<domain><devices><interface type="bridge"><address type="other"></address></interface><redirdev type="tcp" bus="usb"><address type="usb"></address></redirdev></devices></domain>`) != nil {
		t.Fatal("interface address type was treated as the redirection address type")
	}
	if redirdevsWithInvalidAddressType("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if redirdevsWithInvalidAddressType("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevAddressType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevAddressTypes": []missingRedirdevAddressType{{Label: "spicevmc · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevaddresstype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向地址类型", "address", "pci", "virtio-serial", "spapr-vio", "virtio-mmio", "unassigned", "不改设备", "不显示地址类型", "data-tip", "没有写明 USB 重定向地址", "spicevmc · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "other") {
		t.Fatal("rendered notice showed an address type")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevaddresstype", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "地址类型已写明或已省略") {
		t.Fatalf("quiet state: %s", rendered.String())
	}
}
