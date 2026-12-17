package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithMissingAddressDetail(t *testing.T) {
	if controllersWithMissingAddressDetail(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	if controllersWithMissingAddressDetail(`<domain><devices><controller type="usb" index="0"></controller></devices></domain>`) != nil {
		t.Fatal("omitted address was marked")
	}
	if controllersWithMissingAddressDetail(`<domain><devices><controller type="usb" index="0"><address></address></controller></devices></domain>`) != nil {
		t.Fatal("address without a type was marked")
	}
	if controllersWithMissingAddressDetail(`<domain><devices><controller type="usb" index="0"><address type="" bus=""></address></controller></devices></domain>`) != nil {
		t.Fatal("empty address type was marked")
	}
	if controllersWithMissingAddressDetail(`<domain><devices><controller type="usb" index="0"><address type="other" bus=""></address></controller></devices></domain>`) != nil {
		t.Fatal("unknown address type was marked")
	}
	if controllersWithMissingAddressDetail(`<domain><devices><controller type="usb" index="0"><address type=" usb " bus=""></address></controller></devices></domain>`) != nil {
		t.Fatal("spaced address type was marked")
	}
	for _, value := range []string{"pci", "drive", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned"} {
		if controllersWithMissingAddressDetail(`<domain><devices><controller type="usb" index="0"><address type="`+value+`"></address></controller></devices></domain>`) != nil {
			t.Fatalf("address type %q without a required detail was marked", value)
		}
	}
	usb := controllersWithMissingAddressDetail(`<domain><devices><controller type="usb" index="0"><address type="usb"></address></controller></devices></domain>`)
	if len(usb) != 1 || usb[0].Type != "usb" || usb[0].Index != "0" {
		t.Fatalf("usb without bus: %+v", usb)
	}
	blankBus := controllersWithMissingAddressDetail(`<domain><devices><controller type="scsi" index="1"><address type="usb" bus="   "></address></controller></devices></domain>`)
	if len(blankBus) != 1 || blankBus[0].Type != "scsi" || blankBus[0].Index != "1" {
		t.Fatalf("blank usb bus: %+v", blankBus)
	}
	if controllersWithMissingAddressDetail(`<domain><devices><controller type="usb" index="0"><address type="usb" bus="0"></address></controller></devices></domain>`) != nil {
		t.Fatal("usb address with a bus was marked")
	}
	serial := controllersWithMissingAddressDetail(`<domain><devices><controller type="virtio-serial" index="2"><address type="virtio-serial" bus="0" port="1"></address></controller></devices></domain>`)
	if len(serial) != 1 || serial[0].Type != "virtio-serial" || serial[0].Index != "2" {
		t.Fatalf("virtio-serial without controller: %+v", serial)
	}
	blankController := controllersWithMissingAddressDetail(`<domain><devices><controller type="ccid" index="3"><address type="ccid" controller="  "></address></controller></devices></domain>`)
	if len(blankController) != 1 || blankController[0].Type != "ccid" || blankController[0].Index != "3" {
		t.Fatalf("blank ccid controller: %+v", blankController)
	}
	if controllersWithMissingAddressDetail(`<domain><devices><controller type="ccid" index="0"><address type="ccid" controller="0"></address></controller></devices></domain>`) != nil {
		t.Fatal("ccid address with a controller was marked")
	}
	if controllersWithMissingAddressDetail(`<domain><devices><controller type="virtio-serial" index="0"><address type="virtio-serial" controller="1"></address></controller></devices></domain>`) != nil {
		t.Fatal("virtio-serial address with a controller was marked")
	}
	unnamed := controllersWithMissingAddressDetail(`<domain><devices><controller><address type="usb" bus=""></address></controller></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" || unnamed[0].Index != "" {
		t.Fatalf("unnamed: %+v", unnamed)
	}
	mixed := controllersWithMissingAddressDetail(`<domain><devices><controller type="usb" index="0"><address type="usb" bus="1"></address></controller><controller type="usb" index="1"></controller><controller type="scsi" index="2"><address type="ccid"></address></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" || mixed[0].Index != "2" {
		t.Fatalf("one empty detail among controllers: %+v", mixed)
	}
	if controllersWithMissingAddressDetail(`<domain><devices><controller type="usb" index="0" bus=""><address type="pci"></address></controller></devices></domain>`) != nil {
		t.Fatal("controller bus was treated as an address detail")
	}
	if controllersWithMissingAddressDetail(`<domain><devices><hub type="usb"><address type="usb"></address></hub></devices></domain>`) != nil {
		t.Fatal("hub address detail was marked as a controller")
	}
	if controllersWithMissingAddressDetail(`<domain><devices><controller type="usb" index="0"><address type="usb" bus="0"><address type="usb"></address></address></controller></devices></domain>`) != nil {
		t.Fatal("nested address was treated as the controller address")
	}
	if controllersWithMissingAddressDetail(`<domain><devices><interface type="bridge"><address type="usb"></address></interface><controller type="usb" index="0"><address type="pci"></address></controller></devices></domain>`) != nil {
		t.Fatal("interface address detail was treated as the controller address detail")
	}
	if controllersWithMissingAddressDetail(`<domain><controller type="usb" index="0"><address type="usb"></address></controller></domain>`) != nil {
		t.Fatal("controller outside devices was marked")
	}
	if controllersWithMissingAddressDetail("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if controllersWithMissingAddressDetail("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingControllerAddressDetail(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerAddressDetails": []missingControllerAddressDetail{{Type: "usb", Index: "0"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrolleraddressdetail", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器地址细节", "usb", "virtio-serial", "ccid", "controller", "不改控制器", "不显示地址细节", "data-tip", "没有写明控制器地址", "未写类型", "0"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, `bus=""`) || strings.Contains(body, `controller=""`) {
		t.Fatal("rendered notice showed an address detail")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrolleraddressdetail", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "控制器地址细节已写明或已省略") {
		t.Fatalf("quiet state: %s", rendered.String())
	}
}
