package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestWatchdogsWithMissingAddressDetail(t *testing.T) {
	if watchdogsWithMissingAddressDetail(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a watchdog was marked")
	}
	if watchdogsWithMissingAddressDetail(`<domain><devices><watchdog model="i6300esb"></watchdog></devices></domain>`) != nil {
		t.Fatal("omitted address was marked")
	}
	if watchdogsWithMissingAddressDetail(`<domain><devices><watchdog model="i6300esb"><address></address></watchdog></devices></domain>`) != nil {
		t.Fatal("address without a type was marked")
	}
	if watchdogsWithMissingAddressDetail(`<domain><devices><watchdog model="i6300esb"><address type="" bus=""></address></watchdog></devices></domain>`) != nil {
		t.Fatal("empty address type was marked")
	}
	if watchdogsWithMissingAddressDetail(`<domain><devices><watchdog model="i6300esb"><address type="other" bus=""></address></watchdog></devices></domain>`) != nil {
		t.Fatal("unknown address type was marked")
	}
	if watchdogsWithMissingAddressDetail(`<domain><devices><watchdog model="i6300esb"><address type=" usb " bus=""></address></watchdog></devices></domain>`) != nil {
		t.Fatal("spaced address type was marked")
	}
	for _, value := range []string{"pci", "drive", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned"} {
		if watchdogsWithMissingAddressDetail(`<domain><devices><watchdog model="i6300esb"><address type="`+value+`"></address></watchdog></devices></domain>`) != nil {
			t.Fatalf("address type %q without a required detail was marked", value)
		}
	}
	usb := watchdogsWithMissingAddressDetail(`<domain><devices><watchdog model="i6300esb"><address type="usb"></address></watchdog></devices></domain>`)
	if len(usb) != 1 || usb[0].Model != "i6300esb" {
		t.Fatalf("usb without bus = %+v", usb)
	}
	blankBus := watchdogsWithMissingAddressDetail(`<domain><devices><watchdog model="ib700"><address type="usb" bus="   "></address></watchdog></devices></domain>`)
	if len(blankBus) != 1 || blankBus[0].Model != "ib700" {
		t.Fatalf("blank usb bus = %+v", blankBus)
	}
	if watchdogsWithMissingAddressDetail(`<domain><devices><watchdog model="i6300esb"><address type="usb" bus="0"></address></watchdog></devices></domain>`) != nil {
		t.Fatal("usb bus was marked")
	}
	serial := watchdogsWithMissingAddressDetail(`<domain><devices><watchdog model="itco"><address type="virtio-serial" bus="0" port="1"></address></watchdog></devices></domain>`)
	if len(serial) != 1 || serial[0].Model != "itco" {
		t.Fatalf("virtio-serial without controller = %+v", serial)
	}
	blankController := watchdogsWithMissingAddressDetail(`<domain><devices><watchdog model="diag288"><address type="ccid" controller="  "></address></watchdog></devices></domain>`)
	if len(blankController) != 1 || blankController[0].Model != "diag288" {
		t.Fatalf("blank ccid controller = %+v", blankController)
	}
	if watchdogsWithMissingAddressDetail(`<domain><devices><watchdog model="i6300esb"><address type="ccid" controller="0"></address></watchdog></devices></domain>`) != nil {
		t.Fatal("ccid controller was marked")
	}
	if watchdogsWithMissingAddressDetail(`<domain><devices><watchdog model="i6300esb"><address type="virtio-serial" controller="1"></address></watchdog></devices></domain>`) != nil {
		t.Fatal("virtio-serial controller was marked")
	}
	unnamed := watchdogsWithMissingAddressDetail(`<domain><devices><watchdog><address type="usb" bus=""></address></watchdog></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := watchdogsWithMissingAddressDetail(`<domain><devices><watchdog model="i6300esb"><address type="usb" bus="1"></address></watchdog><watchdog model="ib700"></watchdog><watchdog model="itco"><address type="ccid"></address></watchdog></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "itco" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if strings.Contains(mixed[0].Model, "ccid") || strings.Contains(mixed[0].Model, "bus") {
		t.Fatal("model leaked an address detail")
	}
	if watchdogsWithMissingAddressDetail(`<domain><devices><watchdog model="i6300esb" bus=""></watchdog></devices></domain>`) != nil {
		t.Fatal("watchdog bus was treated as an address detail")
	}
	if watchdogsWithMissingAddressDetail(`<domain><devices><sound model="ich9"><address type="usb"></address></sound></devices></domain>`) != nil {
		t.Fatal("sound address detail was marked as a watchdog")
	}
	if watchdogsWithMissingAddressDetail(`<domain><devices><watchdog model="i6300esb"><alias name="wd1"><address type="usb"></address></alias></watchdog></devices></domain>`) != nil {
		t.Fatal("nested address was marked")
	}
	if watchdogsWithMissingAddressDetail(`<domain><devices><interface type="bridge"><address type="usb"></address></interface><watchdog model="i6300esb"><address type="pci"></address></watchdog></devices></domain>`) != nil {
		t.Fatal("interface address detail was treated as the watchdog address detail")
	}
	if watchdogsWithMissingAddressDetail(`<domain><watchdog model="i6300esb"><address type="usb"></address></watchdog></domain>`) != nil {
		t.Fatal("watchdog outside devices was marked")
	}
	if watchdogsWithMissingAddressDetail("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if watchdogsWithMissingAddressDetail("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingWatchdogAddressDetail(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingWatchdogAddressDetails": []missingWatchdogAddressDetail{{Model: "i6300esb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogaddressdetail", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明看门狗地址细节", "usb", "virtio-serial", "ccid", "controller", "不改看门狗", "不显示地址细节", "data-tip", "没有写明看门狗总线", "i6300esb", "未写型号"} {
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
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingwatchdogaddressdetail", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些看门狗已有已知 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "看门狗地址细节已写明或已省略，没有看门狗，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
