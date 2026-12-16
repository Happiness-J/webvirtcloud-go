package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVSocksWithMissingAddressDetail(t *testing.T) {
	if vsocksWithMissingAddressDetail(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a vsock was marked")
	}
	if vsocksWithMissingAddressDetail(`<domain><devices><vsock model="virtio"></vsock></devices></domain>`) != nil {
		t.Fatal("vsock without an address element was marked")
	}
	if vsocksWithMissingAddressDetail(`<domain><devices><vsock model="virtio"><address></address></vsock></devices></domain>`) != nil {
		t.Fatal("vsock without an address type was marked")
	}
	if vsocksWithMissingAddressDetail(`<domain><devices><vsock model="virtio"><address type="" bus=""></address></vsock></devices></domain>`) != nil {
		t.Fatal("empty address type was marked")
	}
	if vsocksWithMissingAddressDetail(`<domain><devices><vsock model="virtio"><address type="other" bus=""></address></vsock></devices></domain>`) != nil {
		t.Fatal("unknown address type was marked")
	}
	if vsocksWithMissingAddressDetail(`<domain><devices><vsock model="virtio"><address type=" usb " bus=""></address></vsock></devices></domain>`) != nil {
		t.Fatal("padded address type was marked")
	}
	for _, value := range []string{"pci", "drive", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned"} {
		if vsocksWithMissingAddressDetail(`<domain><devices><vsock model="virtio"><address type="`+value+`"></address></vsock></devices></domain>`) != nil {
			t.Fatalf("address type %q without a required detail was marked", value)
		}
	}
	usb := vsocksWithMissingAddressDetail(`<domain><devices><vsock model="virtio"><address type="usb"></address></vsock></devices></domain>`)
	if len(usb) != 1 || usb[0].Model != "virtio" {
		t.Fatalf("usb without bus: %+v", usb)
	}
	blankBus := vsocksWithMissingAddressDetail(`<domain><devices><vsock model="virtio"><address type="usb" bus="   "></address></vsock></devices></domain>`)
	if len(blankBus) != 1 || blankBus[0].Model != "virtio" {
		t.Fatalf("blank usb bus: %+v", blankBus)
	}
	if vsocksWithMissingAddressDetail(`<domain><devices><vsock model="virtio"><address type="usb" bus="0"></address></vsock></devices></domain>`) != nil {
		t.Fatal("usb address with a bus was marked")
	}
	serial := vsocksWithMissingAddressDetail(`<domain><devices><vsock model="virtio"><address type="virtio-serial" bus="0" port="1"></address></vsock></devices></domain>`)
	if len(serial) != 1 || serial[0].Model != "virtio" {
		t.Fatalf("virtio-serial without controller: %+v", serial)
	}
	blankController := vsocksWithMissingAddressDetail(`<domain><devices><vsock model="other"><address type="ccid" controller="  "></address></vsock></devices></domain>`)
	if len(blankController) != 1 || blankController[0].Model != "other" {
		t.Fatalf("blank ccid controller: %+v", blankController)
	}
	if vsocksWithMissingAddressDetail(`<domain><devices><vsock model="virtio"><address type="ccid" controller="0"></address></vsock></devices></domain>`) != nil {
		t.Fatal("ccid address with a controller was marked")
	}
	if vsocksWithMissingAddressDetail(`<domain><devices><vsock model="virtio"><address type="virtio-serial" controller="1"></address></vsock></devices></domain>`) != nil {
		t.Fatal("virtio-serial address with a controller was marked")
	}
	unnamed := vsocksWithMissingAddressDetail(`<domain><devices><vsock><address type="usb" bus=""></address></vsock></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed: %+v", unnamed)
	}
	mixed := vsocksWithMissingAddressDetail(`<domain><devices><vsock model="virtio"><address type="usb" bus="1"></address></vsock><vsock model="other"></vsock><vsock model="virtio"><address type="ccid"></address></vsock></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio" {
		t.Fatalf("one empty detail among devices: %+v", mixed)
	}
	if vsocksWithMissingAddressDetail(`<domain><devices><crypto model="virtio"><address type="usb"></address></crypto></devices></domain>`) != nil {
		t.Fatal("crypto address detail was marked as a vsock")
	}
	if vsocksWithMissingAddressDetail(`<domain><devices><vsock model="virtio"><cid address="3"><address type="usb"></address></cid></vsock></devices></domain>`) != nil {
		t.Fatal("nested address was treated as the vsock address")
	}
	if vsocksWithMissingAddressDetail(`<domain><devices><interface type="bridge"><address type="usb"></address></interface><vsock model="virtio"><address type="pci"></address></vsock></devices></domain>`) != nil {
		t.Fatal("interface address detail was treated as the vsock address detail")
	}
	if vsocksWithMissingAddressDetail(`<domain><vsock model="virtio"><address type="usb"></address></vsock></domain>`) != nil {
		t.Fatal("vsock outside devices was marked")
	}
	if vsocksWithMissingAddressDetail("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if vsocksWithMissingAddressDetail("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingVsockAddressDetail(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVsockAddressDetails": []missingVsockAddressDetail{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockaddressdetail", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明客户机套接字地址细节", "usb", "virtio-serial", "ccid", "controller", "不改设备", "不显示地址细节", "data-tip", "没有写明客户机套接字地址", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "bus=\"\"") || strings.Contains(body, "controller=\"\"") {
		t.Fatal("rendered notice showed an address detail")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvsockaddressdetail", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "客户机套接字地址细节已写明或已省略") {
		t.Fatalf("quiet state: %s", rendered.String())
	}
}
