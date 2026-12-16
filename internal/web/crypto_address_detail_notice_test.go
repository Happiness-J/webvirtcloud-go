package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestCryptosWithMissingAddressDetail(t *testing.T) {
	if cryptosWithMissingAddressDetail(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a crypto device was marked")
	}
	if cryptosWithMissingAddressDetail(`<domain><devices><crypto model="virtio"></crypto></devices></domain>`) != nil {
		t.Fatal("crypto without an address element was marked")
	}
	if cryptosWithMissingAddressDetail(`<domain><devices><crypto model="virtio"><address></address></crypto></devices></domain>`) != nil {
		t.Fatal("crypto without an address type was marked")
	}
	if cryptosWithMissingAddressDetail(`<domain><devices><crypto model="virtio"><address type="" bus=""></address></crypto></devices></domain>`) != nil {
		t.Fatal("empty address type was marked")
	}
	if cryptosWithMissingAddressDetail(`<domain><devices><crypto model="virtio"><address type="other" bus=""></address></crypto></devices></domain>`) != nil {
		t.Fatal("unknown address type was marked")
	}
	if cryptosWithMissingAddressDetail(`<domain><devices><crypto model="virtio"><address type=" usb " bus=""></address></crypto></devices></domain>`) != nil {
		t.Fatal("padded address type was marked")
	}
	for _, value := range []string{"pci", "drive", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned"} {
		if cryptosWithMissingAddressDetail(`<domain><devices><crypto model="virtio"><address type="`+value+`"></address></crypto></devices></domain>`) != nil {
			t.Fatalf("address type %q without a required detail was marked", value)
		}
	}
	usb := cryptosWithMissingAddressDetail(`<domain><devices><crypto model="virtio"><address type="usb"></address></crypto></devices></domain>`)
	if len(usb) != 1 || usb[0].Model != "virtio" {
		t.Fatalf("usb without bus: %+v", usb)
	}
	blankBus := cryptosWithMissingAddressDetail(`<domain><devices><crypto model="virtio"><address type="usb" bus="   "></address></crypto></devices></domain>`)
	if len(blankBus) != 1 || blankBus[0].Model != "virtio" {
		t.Fatalf("blank usb bus: %+v", blankBus)
	}
	if cryptosWithMissingAddressDetail(`<domain><devices><crypto model="virtio"><address type="usb" bus="0"></address></crypto></devices></domain>`) != nil {
		t.Fatal("usb address with a bus was marked")
	}
	serial := cryptosWithMissingAddressDetail(`<domain><devices><crypto model="virtio"><address type="virtio-serial" bus="0" port="1"></address></crypto></devices></domain>`)
	if len(serial) != 1 || serial[0].Model != "virtio" {
		t.Fatalf("virtio-serial without controller: %+v", serial)
	}
	blankController := cryptosWithMissingAddressDetail(`<domain><devices><crypto model="other"><address type="ccid" controller="  "></address></crypto></devices></domain>`)
	if len(blankController) != 1 || blankController[0].Model != "other" {
		t.Fatalf("blank ccid controller: %+v", blankController)
	}
	if cryptosWithMissingAddressDetail(`<domain><devices><crypto model="virtio"><address type="ccid" controller="0"></address></crypto></devices></domain>`) != nil {
		t.Fatal("ccid address with a controller was marked")
	}
	if cryptosWithMissingAddressDetail(`<domain><devices><crypto model="virtio"><address type="virtio-serial" controller="1"></address></crypto></devices></domain>`) != nil {
		t.Fatal("virtio-serial address with a controller was marked")
	}
	unnamed := cryptosWithMissingAddressDetail(`<domain><devices><crypto><address type="usb" bus=""></address></crypto></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed: %+v", unnamed)
	}
	mixed := cryptosWithMissingAddressDetail(`<domain><devices><crypto model="virtio"><address type="usb" bus="1"></address></crypto><crypto model="other"></crypto><crypto model="virtio"><address type="ccid"></address></crypto></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio" {
		t.Fatalf("one empty detail among devices: %+v", mixed)
	}
	if cryptosWithMissingAddressDetail(`<domain><devices><sound model="ich9"><address type="usb"></address></sound></devices></domain>`) != nil {
		t.Fatal("sound address detail was marked as a crypto device")
	}
	if cryptosWithMissingAddressDetail(`<domain><devices><crypto model="virtio"><backend model="builtin"><address type="usb"></address></backend></crypto></devices></domain>`) != nil {
		t.Fatal("nested address was treated as the crypto address")
	}
	if cryptosWithMissingAddressDetail(`<domain><devices><interface type="bridge"><address type="usb"></address></interface><crypto model="virtio"><address type="pci"></address></crypto></devices></domain>`) != nil {
		t.Fatal("interface address detail was treated as the crypto address detail")
	}
	if cryptosWithMissingAddressDetail(`<domain><crypto model="virtio"><address type="usb"></address></crypto></domain>`) != nil {
		t.Fatal("crypto outside devices was marked")
	}
	if cryptosWithMissingAddressDetail("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if cryptosWithMissingAddressDetail("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingCryptoAddressDetail(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingCryptoAddressDetails": []missingCryptoAddressDetail{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptoaddressdetail", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明加密设备地址细节", "usb", "virtio-serial", "ccid", "controller", "不改设备", "不显示地址细节", "data-tip", "没有写明加密设备地址", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "bus=\"\"") || strings.Contains(body, "controller=\"\"") {
		t.Fatal("rendered notice showed an address detail")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcryptoaddressdetail", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "加密设备地址细节已写明或已省略") {
		t.Fatalf("quiet state: %s", rendered.String())
	}
}
