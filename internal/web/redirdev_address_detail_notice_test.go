package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithMissingAddressDetail(t *testing.T) {
	if redirdevsWithMissingAddressDetail(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithMissingAddressDetail(`<domain><devices><redirdev type="spicevmc" bus="usb"></redirdev></devices></domain>`) != nil {
		t.Fatal("redirdev without an address element was marked")
	}
	if redirdevsWithMissingAddressDetail(`<domain><devices><redirdev type="tcp" bus="usb"><address></address></redirdev></devices></domain>`) != nil {
		t.Fatal("redirdev without an address type was marked")
	}
	if redirdevsWithMissingAddressDetail(`<domain><devices><redirdev type="tcp"><address type="" bus=""></address></redirdev></devices></domain>`) != nil {
		t.Fatal("empty address type was marked")
	}
	if redirdevsWithMissingAddressDetail(`<domain><devices><redirdev type="unix" bus="usb"><address type="other" bus=""></address></redirdev></devices></domain>`) != nil {
		t.Fatal("unknown address type was marked")
	}
	for _, value := range []string{"pci", "drive", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned"} {
		if redirdevsWithMissingAddressDetail(`<domain><devices><redirdev type="unix" bus="usb"><address type="`+value+`"></address></redirdev></devices></domain>`) != nil {
			t.Fatalf("address type %q without a required detail was marked", value)
		}
	}
	usb := redirdevsWithMissingAddressDetail(`<domain><devices><redirdev type="spicevmc" bus="usb"><address type="usb"></address></redirdev></devices></domain>`)
	if len(usb) != 1 || usb[0].Label != "spicevmc · usb" {
		t.Fatalf("usb without bus: %+v", usb)
	}
	blankBus := redirdevsWithMissingAddressDetail(`<domain><devices><redirdev type="tcp"><address type="usb" bus="   "></address></redirdev></devices></domain>`)
	if len(blankBus) != 1 || blankBus[0].Label != "tcp" {
		t.Fatalf("blank usb bus: %+v", blankBus)
	}
	if redirdevsWithMissingAddressDetail(`<domain><devices><redirdev type="spicevmc" bus="usb"><address type="usb" bus="0"></address></redirdev></devices></domain>`) != nil {
		t.Fatal("usb address with a bus was marked")
	}
	serial := redirdevsWithMissingAddressDetail(`<domain><devices><redirdev type="unix" bus="usb"><address type="virtio-serial" bus="0" port="1"></address></redirdev></devices></domain>`)
	if len(serial) != 1 || serial[0].Label != "unix · usb" {
		t.Fatalf("virtio-serial without controller: %+v", serial)
	}
	if strings.Contains(serial[0].Label, "virtio-serial") {
		t.Fatal("label leaked address type")
	}
	blankController := redirdevsWithMissingAddressDetail(`<domain><devices><redirdev type="tcp"><address type="ccid" controller="  "></address></redirdev></devices></domain>`)
	if len(blankController) != 1 || blankController[0].Label != "tcp" {
		t.Fatalf("blank ccid controller: %+v", blankController)
	}
	if redirdevsWithMissingAddressDetail(`<domain><devices><redirdev type="spicevmc"><address type="ccid" controller="0"></address></redirdev></devices></domain>`) != nil {
		t.Fatal("ccid address with a controller was marked")
	}
	if redirdevsWithMissingAddressDetail(`<domain><devices><redirdev type="unix"><address type="virtio-serial" controller="1"></address></redirdev></devices></domain>`) != nil {
		t.Fatal("virtio-serial address with a controller was marked")
	}
	unnamed := redirdevsWithMissingAddressDetail(`<domain><devices><redirdev><address type="usb" bus=""></address></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("unnamed: %+v", unnamed)
	}
	mixed := redirdevsWithMissingAddressDetail(`<domain><devices><redirdev type="spicevmc"><address type="usb" bus="1"></address></redirdev><redirdev type="tcp" bus="usb"></redirdev><redirdev type="unix"><address type="ccid"></address></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one empty detail among devices: %+v", mixed)
	}
	if redirdevsWithMissingAddressDetail(`<domain><devices><hostdev mode="subsystem" type="usb"><address type="usb"></address></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev address detail was marked as a redirection device")
	}
	if redirdevsWithMissingAddressDetail(`<domain><devices><redirdev type="tcp" bus="usb"><source><address type="usb"></address></source></redirdev></devices></domain>`) != nil {
		t.Fatal("nested address was treated as the device address")
	}
	if redirdevsWithMissingAddressDetail(`<domain><devices><interface type="bridge"><address type="usb"></address></interface><redirdev type="tcp" bus="usb"><address type="pci"></address></redirdev></devices></domain>`) != nil {
		t.Fatal("interface address detail was treated as the redirection address detail")
	}
	if redirdevsWithMissingAddressDetail("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if redirdevsWithMissingAddressDetail("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevAddressDetail(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevAddressDetails": []missingRedirdevAddressDetail{{Label: "spicevmc · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevaddressdetail", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向地址细节", "usb", "virtio-serial", "ccid", "controller", "不改设备", "不显示地址细节", "data-tip", "没有写明 USB 重定向地址类型", "spicevmc · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "bus=\"\"") || strings.Contains(body, "controller=\"\"") {
		t.Fatal("rendered notice showed an address detail")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevaddressdetail", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "地址细节已写明或已省略") {
		t.Fatalf("quiet state: %s", rendered.String())
	}
}
