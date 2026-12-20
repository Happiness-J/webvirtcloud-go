package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInputsWithMissingAddressDetail(t *testing.T) {
	if inputsWithMissingAddressDetail(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an input device was marked")
	}
	if inputsWithMissingAddressDetail(`<domain><devices><input type="tablet" bus="usb"></input></devices></domain>`) != nil {
		t.Fatal("input without an address element was marked")
	}
	if inputsWithMissingAddressDetail(`<domain><devices><input type="mouse" bus="usb"><address></address></input></devices></domain>`) != nil {
		t.Fatal("input without an address type was marked")
	}
	if inputsWithMissingAddressDetail(`<domain><devices><input type="keyboard"><address type="" bus=""></address></input></devices></domain>`) != nil {
		t.Fatal("empty address type was marked")
	}
	if inputsWithMissingAddressDetail(`<domain><devices><input type="mouse" bus="ps2"><address type="other" bus=""></address></input></devices></domain>`) != nil {
		t.Fatal("unknown address type was marked")
	}
	if inputsWithMissingAddressDetail(`<domain><devices><input type="tablet" bus="usb"><address type=" usb " bus=""></address></input></devices></domain>`) != nil {
		t.Fatal("spaced address type was marked")
	}
	for _, value := range []string{"pci", "drive", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned"} {
		if inputsWithMissingAddressDetail(`<domain><devices><input type="keyboard" bus="virtio"><address type="`+value+`"></address></input></devices></domain>`) != nil {
			t.Fatalf("address type %q without a required detail was marked", value)
		}
	}
	usb := inputsWithMissingAddressDetail(`<domain><devices><input type="tablet" bus="usb"><address type="usb"></address></input></devices></domain>`)
	if len(usb) != 1 || usb[0].Label != "tablet · usb" {
		t.Fatalf("usb without bus: %+v", usb)
	}
	blankBus := inputsWithMissingAddressDetail(`<domain><devices><input type="mouse"><address type="usb" bus="   "></address></input></devices></domain>`)
	if len(blankBus) != 1 || blankBus[0].Label != "mouse" {
		t.Fatalf("blank usb bus: %+v", blankBus)
	}
	if inputsWithMissingAddressDetail(`<domain><devices><input type="tablet" bus="usb"><address type="usb" bus="0"></address></input></devices></domain>`) != nil {
		t.Fatal("usb address with a bus was marked")
	}
	serial := inputsWithMissingAddressDetail(`<domain><devices><input type="keyboard" bus="virtio"><address type="virtio-serial" bus="0" port="1"></address></input></devices></domain>`)
	if len(serial) != 1 || serial[0].Label != "keyboard · virtio" {
		t.Fatalf("virtio-serial without controller: %+v", serial)
	}
	if strings.Contains(serial[0].Label, "virtio-serial") {
		t.Fatal("label leaked address type")
	}
	blankController := inputsWithMissingAddressDetail(`<domain><devices><input type="passthrough"><address type="ccid" controller="  "></address></input></devices></domain>`)
	if len(blankController) != 1 || blankController[0].Label != "passthrough" {
		t.Fatalf("blank ccid controller: %+v", blankController)
	}
	if inputsWithMissingAddressDetail(`<domain><devices><input type="evdev"><address type="ccid" controller="0"></address></input></devices></domain>`) != nil {
		t.Fatal("ccid address with a controller was marked")
	}
	if inputsWithMissingAddressDetail(`<domain><devices><input type="keyboard"><address type="virtio-serial" controller="1"></address></input></devices></domain>`) != nil {
		t.Fatal("virtio-serial address with a controller was marked")
	}
	unnamed := inputsWithMissingAddressDetail(`<domain><devices><input><address type="usb" bus=""></address></input></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("unnamed: %+v", unnamed)
	}
	mixed := inputsWithMissingAddressDetail(`<domain><devices><input type="tablet"><address type="usb" bus="1"></address></input><input type="mouse" bus="ps2"></input><input type="keyboard"><address type="ccid"></address></input></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "keyboard" {
		t.Fatalf("one empty detail among devices: %+v", mixed)
	}
	if inputsWithMissingAddressDetail(`<domain><devices><input type="tablet" bus=""></input></devices></domain>`) != nil {
		t.Fatal("input bus was treated as an address detail")
	}
	if inputsWithMissingAddressDetail(`<domain><devices><redirdev type="spicevmc" bus="usb"><address type="usb"></address></redirdev></devices></domain>`) != nil {
		t.Fatal("redirdev address detail was marked as an input device")
	}
	if inputsWithMissingAddressDetail(`<domain><devices><input type="mouse" bus="usb"><source><address type="usb"></address></source></input></devices></domain>`) != nil {
		t.Fatal("nested address was treated as the device address")
	}
	if inputsWithMissingAddressDetail(`<domain><devices><interface type="bridge"><address type="usb"></address></interface><input type="keyboard" bus="usb"><address type="pci"></address></input></devices></domain>`) != nil {
		t.Fatal("interface address detail was treated as the input address detail")
	}
	if inputsWithMissingAddressDetail(`<domain><input type="mouse"><address type="usb"></address></input></domain>`) != nil {
		t.Fatal("input outside devices was marked")
	}
	if inputsWithMissingAddressDetail("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if inputsWithMissingAddressDetail("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingInputAddressDetail(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingInputAddressDetails": []missingInputAddressDetail{{Label: "tablet · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputaddressdetail", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明输入设备地址细节", "usb", "virtio-serial", "ccid", "controller", "不改设备", "不显示地址细节", "data-tip", "没有写明输入设备地址", "tablet · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"bus=\"\"", "controller=\"\"", "0x1a"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an address detail via %s: %s", secret, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinginputaddressdetail", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些输入设备已有已知 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "输入设备地址细节已写明或已省略，没有输入设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
