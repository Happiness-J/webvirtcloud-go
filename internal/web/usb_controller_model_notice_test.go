package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestUSBControllersWithoutModel(t *testing.T) {
	if usbControllersWithoutModel(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a controller was marked")
	}
	if usbControllersWithoutModel(`<domain><devices><controller type="scsi" model="virtio-scsi"></controller></devices></domain>`) {
		t.Fatal("SCSI controller was marked")
	}
	if !usbControllersWithoutModel(`<domain><devices><controller type="usb"></controller></devices></domain>`) {
		t.Fatal("USB controller without a model was not marked")
	}
	if !usbControllersWithoutModel(`<domain><devices><controller type="usb" model="  "></controller></devices></domain>`) {
		t.Fatal("blank model was not marked")
	}
	if !usbControllersWithoutModel(`<domain><devices><controller type="usb" model="other"></controller></devices></domain>`) {
		t.Fatal("unknown model was not marked")
	}
	for _, model := range []string{"piix3-uhci", "ehci", "nec-xhci", "qemu-xhci", "none", "qusb2"} {
		if usbControllersWithoutModel(`<domain><devices><controller type="usb" model="` + model + `"></controller></devices></domain>`) {
			t.Fatalf("%s was marked", model)
		}
	}
	if !usbControllersWithoutModel(`<domain><devices><controller type="usb" model="qemu-xhci"></controller><controller type="usb"></controller></devices></domain>`) {
		t.Fatal("one unset model among known models was not marked")
	}
	if usbControllersWithoutModel("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if usbControllersWithoutModel("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingUSBControllerModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingUSBControllerModel": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingusbcontrollermodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 控制器型号", "model", "qemu-xhci", "不改控制器", "data-tip", "没有写明控制器类型", "没有写明 SCSI 控制器型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingusbcontrollermodel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有 USB 控制器") {
		t.Fatal("empty data rendered the missing notice")
	}
}
