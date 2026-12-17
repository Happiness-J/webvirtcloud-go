package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTPMsWithMissingAddressDetail(t *testing.T) {
	if tpmsWithMissingAddressDetail(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a TPM was marked")
	}
	if tpmsWithMissingAddressDetail(`<domain><devices><tpm model="tpm-crb"></tpm></devices></domain>`) != nil {
		t.Fatal("omitted address was marked")
	}
	if tpmsWithMissingAddressDetail(`<domain><devices><tpm model="tpm-crb"><address></address></tpm></devices></domain>`) != nil {
		t.Fatal("address without a type was marked")
	}
	if tpmsWithMissingAddressDetail(`<domain><devices><tpm model="tpm-crb"><address type="" bus=""></address></tpm></devices></domain>`) != nil {
		t.Fatal("empty address type was marked")
	}
	if tpmsWithMissingAddressDetail(`<domain><devices><tpm model="tpm-crb"><address type="other" bus=""></address></tpm></devices></domain>`) != nil {
		t.Fatal("unknown address type was marked")
	}
	if tpmsWithMissingAddressDetail(`<domain><devices><tpm model="tpm-crb"><address type=" usb " bus=""></address></tpm></devices></domain>`) != nil {
		t.Fatal("spaced address type was marked")
	}
	for _, value := range []string{"pci", "drive", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned"} {
		if tpmsWithMissingAddressDetail(`<domain><devices><tpm model="tpm-crb"><address type="`+value+`"></address></tpm></devices></domain>`) != nil {
			t.Fatalf("address type %s without a required detail was marked", value)
		}
	}
	usb := tpmsWithMissingAddressDetail(`<domain><devices><tpm model="tpm-crb"><address type="usb"></address></tpm></devices></domain>`)
	if len(usb) != 1 || usb[0].Model != "tpm-crb" {
		t.Fatalf("usb without bus = %+v", usb)
	}
	blankBus := tpmsWithMissingAddressDetail(`<domain><devices><tpm model="tpm-tis"><address type="usb" bus="   "></address></tpm></devices></domain>`)
	if len(blankBus) != 1 || blankBus[0].Model != "tpm-tis" {
		t.Fatalf("blank usb bus = %+v", blankBus)
	}
	if tpmsWithMissingAddressDetail(`<domain><devices><tpm model="tpm-crb"><address type="usb" bus="0"></address></tpm></devices></domain>`) != nil {
		t.Fatal("usb bus was marked")
	}
	serial := tpmsWithMissingAddressDetail(`<domain><devices><tpm model="tpm-tis"><address type="virtio-serial" bus="0" port="1"></address></tpm></devices></domain>`)
	if len(serial) != 1 || serial[0].Model != "tpm-tis" {
		t.Fatalf("virtio-serial without controller = %+v", serial)
	}
	blankController := tpmsWithMissingAddressDetail(`<domain><devices><tpm model="tpm-crb"><address type="ccid" controller="  "></address></tpm></devices></domain>`)
	if len(blankController) != 1 || blankController[0].Model != "tpm-crb" {
		t.Fatalf("blank ccid controller = %+v", blankController)
	}
	if tpmsWithMissingAddressDetail(`<domain><devices><tpm model="tpm-crb"><address type="ccid" controller="0"></address></tpm></devices></domain>`) != nil {
		t.Fatal("ccid controller was marked")
	}
	if tpmsWithMissingAddressDetail(`<domain><devices><tpm model="tpm-crb"><address type="virtio-serial" controller="1"></address></tpm></devices></domain>`) != nil {
		t.Fatal("virtio-serial controller was marked")
	}
	unnamed := tpmsWithMissingAddressDetail(`<domain><devices><tpm><address type="usb" bus=""></address></tpm></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := tpmsWithMissingAddressDetail(`<domain><devices><tpm model="tpm-crb"><address type="usb" bus="1"></address></tpm><tpm model="tpm-tis"></tpm><tpm model="spapr-tpm"><address type="ccid"></address></tpm></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "spapr-tpm" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if strings.Contains(mixed[0].Model, "ccid") || strings.Contains(mixed[0].Model, "bus") {
		t.Fatal("model leaked an address detail")
	}
	if tpmsWithMissingAddressDetail(`<domain><devices><tpm model="tpm-crb" bus=""></tpm></devices></domain>`) != nil {
		t.Fatal("tpm bus was treated as an address detail")
	}
	if tpmsWithMissingAddressDetail(`<domain><devices><watchdog model="i6300esb"><address type="usb"></address></watchdog></devices></domain>`) != nil {
		t.Fatal("watchdog address detail was marked as a TPM")
	}
	if tpmsWithMissingAddressDetail(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><address type="usb"></address></backend></tpm></devices></domain>`) != nil {
		t.Fatal("nested address was marked")
	}
	if tpmsWithMissingAddressDetail(`<domain><devices><interface type="bridge"><address type="usb"></address></interface><tpm model="tpm-crb"><address type="pci"></address></tpm></devices></domain>`) != nil {
		t.Fatal("interface address detail was treated as the TPM address detail")
	}
	if tpmsWithMissingAddressDetail(`<domain><tpm model="tpm-crb"><address type="usb"></address></tpm></domain>`) != nil {
		t.Fatal("tpm outside devices was marked")
	}
	if tpmsWithMissingAddressDetail("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if tpmsWithMissingAddressDetail("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingTPMAddressDetail(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTPMAddressDetails": []missingTPMAddressDetail{{Model: "tpm-crb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmaddressdetail", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明可信平台模块地址细节", "usb", "virtio-serial", "ccid", "controller", "不改设备", "不显示地址细节", "data-tip", "没有写明可信平台模块地址", "tpm-crb", "未写型号"} {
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
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmaddressdetail", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些可信平台模块已有已知 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "可信平台模块地址细节已写明或已省略，没有可信平台模块，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
