package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestShmemsWithMissingAddressDetail(t *testing.T) {
	if shmemsWithMissingAddressDetail(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without shared memory was marked")
	}
	if shmemsWithMissingAddressDetail(`<domain><devices><shmem name="extra"></shmem></devices></domain>`) != nil {
		t.Fatal("omitted address was marked")
	}
	if shmemsWithMissingAddressDetail(`<domain><devices><shmem name="extra"><address></address></shmem></devices></domain>`) != nil {
		t.Fatal("address without a type was marked")
	}
	if shmemsWithMissingAddressDetail(`<domain><devices><shmem name="extra"><address type="" bus=""></address></shmem></devices></domain>`) != nil {
		t.Fatal("empty address type was marked")
	}
	if shmemsWithMissingAddressDetail(`<domain><devices><shmem name="extra"><address type="other" bus=""></address></shmem></devices></domain>`) != nil {
		t.Fatal("unknown address type was marked")
	}
	if shmemsWithMissingAddressDetail(`<domain><devices><shmem name="extra"><address type=" usb " bus=""></address></shmem></devices></domain>`) != nil {
		t.Fatal("spaced address type was marked")
	}
	for _, value := range []string{"pci", "drive", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned"} {
		if shmemsWithMissingAddressDetail(`<domain><devices><shmem name="extra"><address type="`+value+`"></address></shmem></devices></domain>`) != nil {
			t.Fatalf("address type %s without a required detail was marked", value)
		}
	}
	blankBus := shmemsWithMissingAddressDetail(`<domain><devices><shmem name="doorbell"><address type="usb" bus="  "></address></shmem></devices></domain>`)
	if len(blankBus) != 1 || blankBus[0].Name != "doorbell" {
		t.Fatalf("blank usb bus = %+v", blankBus)
	}
	if shmemsWithMissingAddressDetail(`<domain><devices><shmem name="extra"><address type="usb" bus="0"></address></shmem></devices></domain>`) != nil {
		t.Fatal("usb bus was marked")
	}
	serial := shmemsWithMissingAddressDetail(`<domain><devices><shmem name="plain"><address type="virtio-serial" bus="0" port="1"></address></shmem></devices></domain>`)
	if len(serial) != 1 || serial[0].Name != "plain" {
		t.Fatalf("virtio-serial without controller = %+v", serial)
	}
	blankController := shmemsWithMissingAddressDetail(`<domain><devices><shmem name="extra"><address type="ccid" controller="  "></address></shmem></devices></domain>`)
	if len(blankController) != 1 || blankController[0].Name != "extra" {
		t.Fatalf("blank ccid controller = %+v", blankController)
	}
	if shmemsWithMissingAddressDetail(`<domain><devices><shmem name="extra"><address type="ccid" controller="0"></address></shmem></devices></domain>`) != nil {
		t.Fatal("ccid controller was marked")
	}
	if shmemsWithMissingAddressDetail(`<domain><devices><shmem name="extra"><address type="virtio-serial" controller="1"></address></shmem></devices></domain>`) != nil {
		t.Fatal("virtio-serial controller was marked")
	}
	unnamed := shmemsWithMissingAddressDetail(`<domain><devices><shmem><address type="usb" bus=""></address></shmem></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Name != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	padded := shmemsWithMissingAddressDetail(`<domain><devices><shmem name=" extra "><address type="usb"></address></shmem></devices></domain>`)
	if len(padded) != 1 || padded[0].Name != "extra" {
		t.Fatalf("padded name = %+v", padded)
	}
	mixed := shmemsWithMissingAddressDetail(`<domain><devices><shmem name="ok"><address type="usb" bus="1"></address></shmem><shmem name="plain"></shmem><shmem name="bad"><address type="ccid"></address></shmem></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Name != "bad" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if strings.Contains(mixed[0].Name, "ccid") || strings.Contains(mixed[0].Name, "bus") {
		t.Fatal("name leaked an address detail")
	}
	if shmemsWithMissingAddressDetail(`<domain><devices><shmem name="extra" bus=""><address type="pci"></address></shmem></devices></domain>`) != nil {
		t.Fatal("shmem bus was treated as an address detail")
	}
	if shmemsWithMissingAddressDetail(`<domain><devices><sound model="ich9"><address type="usb"></address></sound></devices></domain>`) != nil {
		t.Fatal("sound address detail was marked as shared memory")
	}
	if shmemsWithMissingAddressDetail(`<domain><devices><shmem name="extra"><server><address type="usb"></address></server></shmem></devices></domain>`) != nil {
		t.Fatal("nested address was marked")
	}
	if shmemsWithMissingAddressDetail(`<domain><devices><interface type="bridge"><address type="usb"></address></interface><shmem name="extra"><address type="pci"></address></shmem></devices></domain>`) != nil {
		t.Fatal("interface address detail was treated as the shared-memory address detail")
	}
	if shmemsWithMissingAddressDetail(`<domain><shmem name="extra"><address type="usb"></address></shmem></domain>`) != nil {
		t.Fatal("shared memory outside devices was marked")
	}
	if shmemsWithMissingAddressDetail("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if shmemsWithMissingAddressDetail("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingShmemAddressDetail(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingShmemAddressDetails": []missingShmemAddressDetail{{Name: "doorbell"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemaddressdetail", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明共享内存地址细节", "usb", "virtio-serial", "ccid", "controller", "不改共享内存", "不显示地址细节", "data-tip", "没有写明共享内存地址", "doorbell", "未写名称"} {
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
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemaddressdetail", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些共享内存已有已知 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "共享内存地址细节已写明或已省略，没有共享内存，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
