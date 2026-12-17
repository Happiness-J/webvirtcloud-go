package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestPanicsWithMissingAddressDetail(t *testing.T) {
	if panicsWithMissingAddressDetail(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a panic device was marked")
	}
	if panicsWithMissingAddressDetail(`<domain><devices><panic model="isa"></panic></devices></domain>`) != nil {
		t.Fatal("panic without an address element was marked")
	}
	if panicsWithMissingAddressDetail(`<domain><devices><panic model="isa"><address></address></panic></devices></domain>`) != nil {
		t.Fatal("panic without an address type was marked")
	}
	if panicsWithMissingAddressDetail(`<domain><devices><panic model="isa"><address type="" bus=""></address></panic></devices></domain>`) != nil {
		t.Fatal("blank address type was marked")
	}
	if panicsWithMissingAddressDetail(`<domain><devices><panic model="isa"><address type="other" bus=""></address></panic></devices></domain>`) != nil {
		t.Fatal("unknown address type was marked")
	}
	if panicsWithMissingAddressDetail(`<domain><devices><panic model="isa"><address type=" usb " bus=""></address></panic></devices></domain>`) != nil {
		t.Fatal("padded address type was treated as known")
	}
	for _, value := range []string{"pci", "drive", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned"} {
		if panicsWithMissingAddressDetail(`<domain><devices><panic model="isa"><address type="`+value+`"></address></panic></devices></domain>`) != nil {
			t.Fatalf("address type %s without a required detail was marked", value)
		}
	}
	usb := panicsWithMissingAddressDetail(`<domain><devices><panic model="isa"><address type="usb"></address></panic></devices></domain>`)
	if len(usb) != 1 || usb[0].Model != "isa" {
		t.Fatal("usb address without bus was not marked")
	}
	blankBus := panicsWithMissingAddressDetail(`<domain><devices><panic model="pvpanic"><address type="usb" bus="   "></address></panic></devices></domain>`)
	if len(blankBus) != 1 || blankBus[0].Model != "pvpanic" {
		t.Fatal("whitespace bus was not marked")
	}
	if panicsWithMissingAddressDetail(`<domain><devices><panic model="isa"><address type="usb" bus="0"></address></panic></devices></domain>`) != nil {
		t.Fatal("usb address with bus was marked")
	}
	serial := panicsWithMissingAddressDetail(`<domain><devices><panic model="hyperv"><address type="virtio-serial" bus="0" port="1"></address></panic></devices></domain>`)
	if len(serial) != 1 || serial[0].Model != "hyperv" {
		t.Fatal("virtio-serial address without controller was not marked")
	}
	blankController := panicsWithMissingAddressDetail(`<domain><devices><panic model="s390"><address type="ccid" controller="  "></address></panic></devices></domain>`)
	if len(blankController) != 1 || blankController[0].Model != "s390" {
		t.Fatal("whitespace controller was not marked")
	}
	if panicsWithMissingAddressDetail(`<domain><devices><panic model="isa"><address type="ccid" controller="0"></address></panic></devices></domain>`) != nil {
		t.Fatal("ccid address with controller was marked")
	}
	if panicsWithMissingAddressDetail(`<domain><devices><panic model="isa"><address type="virtio-serial" controller="1"></address></panic></devices></domain>`) != nil {
		t.Fatal("virtio-serial address with controller was marked")
	}
	unnamed := panicsWithMissingAddressDetail(`<domain><devices><panic><address type="usb" bus=""></address></panic></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatal("panic without a model was not marked")
	}
	mixed := panicsWithMissingAddressDetail(`<domain><devices><panic model="isa"><address type="usb" bus="1"></address></panic><panic model="pseries"></panic><panic model="s390"><address type="ccid"></address></panic></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "s390" {
		t.Fatal("one missing detail among addressed devices was not marked")
	}
	if panicsWithMissingAddressDetail(`<domain><devices><panic model="isa" bus=""><address type="pci"></address></panic></devices></domain>`) != nil {
		t.Fatal("panic bus was treated as an address detail")
	}
	if panicsWithMissingAddressDetail(`<domain><devices><hub type="usb"><address type="usb"></address></hub></devices></domain>`) != nil {
		t.Fatal("hub address detail was marked as a panic device")
	}
	if panicsWithMissingAddressDetail(`<domain><devices><panic model="isa"><address type="usb" bus="0"><address type="usb"></address></address></panic></devices></domain>`) != nil {
		t.Fatal("nested address was marked")
	}
	if panicsWithMissingAddressDetail(`<domain><devices><interface type="bridge"><address type="usb"></address></interface><panic model="isa"><address type="pci"></address></panic></devices></domain>`) != nil {
		t.Fatal("interface address detail was treated as the panic address detail")
	}
	if panicsWithMissingAddressDetail(`<domain><panic model="isa"><address type="usb"></address></panic></domain>`) != nil {
		t.Fatal("panic outside devices was marked")
	}
	if panicsWithMissingAddressDetail(`<domain><features><vmcoreinfo state="on"/></features></domain>`) != nil {
		t.Fatal("vmcoreinfo without a panic device was marked")
	}
	if panicsWithMissingAddressDetail("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if panicsWithMissingAddressDetail("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingPanicAddressDetail(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingPanicAddressDetails": []missingPanicAddressDetail{{Model: "isa"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpanicaddressdetail", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明崩溃通知地址细节", "address type", "usb", "bus", "virtio-serial", "ccid", "controller", "不改设备", "data-tip", "没有写明崩溃通知地址", "isa", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, `bus="`) || strings.Contains(body, "controller=") {
		t.Fatal("rendered notice showed an address detail")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpanicaddressdetail", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些崩溃通知已有已知 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
