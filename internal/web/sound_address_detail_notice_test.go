package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundsWithMissingAddressDetail(t *testing.T) {
	if soundsWithMissingAddressDetail(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a sound device was marked")
	}
	if soundsWithMissingAddressDetail(`<domain><devices><sound model="ich9"></sound></devices></domain>`) != nil {
		t.Fatal("sound without an address element was marked")
	}
	if soundsWithMissingAddressDetail(`<domain><devices><sound model="ich9"><address></address></sound></devices></domain>`) != nil {
		t.Fatal("sound without an address type was marked")
	}
	if soundsWithMissingAddressDetail(`<domain><devices><sound model="usb"><address type="" bus=""></address></sound></devices></domain>`) != nil {
		t.Fatal("empty address type was marked")
	}
	if soundsWithMissingAddressDetail(`<domain><devices><sound model="virtio"><address type="other" bus=""></address></sound></devices></domain>`) != nil {
		t.Fatal("unknown address type was marked")
	}
	if soundsWithMissingAddressDetail(`<domain><devices><sound model="ich9"><address type=" usb " bus=""></address></sound></devices></domain>`) != nil {
		t.Fatal("padded address type was marked")
	}
	for _, value := range []string{"pci", "drive", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned"} {
		if soundsWithMissingAddressDetail(`<domain><devices><sound model="ich9"><address type="`+value+`"></address></sound></devices></domain>`) != nil {
			t.Fatalf("address type %q without a required detail was marked", value)
		}
	}
	usb := soundsWithMissingAddressDetail(`<domain><devices><sound model="usb"><address type="usb"></address></sound></devices></domain>`)
	if len(usb) != 1 || usb[0].Model != "usb" {
		t.Fatalf("usb without bus: %+v", usb)
	}
	blankBus := soundsWithMissingAddressDetail(`<domain><devices><sound model="ich9"><address type="usb" bus="   "></address></sound></devices></domain>`)
	if len(blankBus) != 1 || blankBus[0].Model != "ich9" {
		t.Fatalf("blank usb bus: %+v", blankBus)
	}
	if soundsWithMissingAddressDetail(`<domain><devices><sound model="usb"><address type="usb" bus="0"></address></sound></devices></domain>`) != nil {
		t.Fatal("usb address with a bus was marked")
	}
	serial := soundsWithMissingAddressDetail(`<domain><devices><sound model="virtio"><address type="virtio-serial" bus="0" port="1"></address></sound></devices></domain>`)
	if len(serial) != 1 || serial[0].Model != "virtio" {
		t.Fatalf("virtio-serial without controller: %+v", serial)
	}
	blankController := soundsWithMissingAddressDetail(`<domain><devices><sound model="ac97"><address type="ccid" controller="  "></address></sound></devices></domain>`)
	if len(blankController) != 1 || blankController[0].Model != "ac97" {
		t.Fatalf("blank ccid controller: %+v", blankController)
	}
	if soundsWithMissingAddressDetail(`<domain><devices><sound model="ich6"><address type="ccid" controller="0"></address></sound></devices></domain>`) != nil {
		t.Fatal("ccid address with a controller was marked")
	}
	if soundsWithMissingAddressDetail(`<domain><devices><sound model="es1370"><address type="virtio-serial" controller="1"></address></sound></devices></domain>`) != nil {
		t.Fatal("virtio-serial address with a controller was marked")
	}
	unnamed := soundsWithMissingAddressDetail(`<domain><devices><sound><address type="usb" bus=""></address></sound></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed: %+v", unnamed)
	}
	mixed := soundsWithMissingAddressDetail(`<domain><devices><sound model="ich9"><address type="usb" bus="1"></address></sound><sound model="ac97"></sound><sound model="virtio"><address type="ccid"></address></sound></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "virtio" {
		t.Fatalf("one empty detail among devices: %+v", mixed)
	}
	if soundsWithMissingAddressDetail(`<domain><devices><redirdev type="tcp" bus="usb"><address type="usb"></address></redirdev></devices></domain>`) != nil {
		t.Fatal("redirdev address detail was marked as a sound device")
	}
	if soundsWithMissingAddressDetail(`<domain><devices><sound model="ich9"><audio id="1"><address type="usb"></address></audio></sound></devices></domain>`) != nil {
		t.Fatal("nested address was treated as the sound address")
	}
	if soundsWithMissingAddressDetail(`<domain><devices><interface type="bridge"><address type="usb"></address></interface><sound model="ich9"><address type="pci"></address></sound></devices></domain>`) != nil {
		t.Fatal("interface address detail was treated as the sound address detail")
	}
	if soundsWithMissingAddressDetail("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if soundsWithMissingAddressDetail("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingSoundAddressDetail(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSoundAddressDetails": []missingSoundAddressDetail{{Model: "usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundaddressdetail", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明声卡地址细节", "usb", "virtio-serial", "ccid", "controller", "不改声卡", "不显示地址细节", "data-tip", "没有写明声卡地址", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "bus=\"\"") || strings.Contains(body, "controller=\"\"") {
		t.Fatal("rendered notice showed an address detail")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundaddressdetail", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "声卡地址细节已写明或已省略") {
		t.Fatalf("quiet state: %s", rendered.String())
	}
}
