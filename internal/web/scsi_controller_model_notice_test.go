package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSCSIControllersWithoutModel(t *testing.T) {
	if scsiControllersWithoutModel(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a controller was marked")
	}
	if scsiControllersWithoutModel(`<domain><devices><controller type="usb" model="qemu-xhci"></controller></devices></domain>`) {
		t.Fatal("USB controller was marked")
	}
	if !scsiControllersWithoutModel(`<domain><devices><controller type="scsi"></controller></devices></domain>`) {
		t.Fatal("SCSI controller without a model was not marked")
	}
	if !scsiControllersWithoutModel(`<domain><devices><controller type="scsi" model="other"></controller></devices></domain>`) {
		t.Fatal("unknown model was not marked")
	}
	for _, model := range []string{"virtio-scsi", "lsilogic", "auto"} {
		if scsiControllersWithoutModel(`<domain><devices><controller type="scsi" model="` + model + `"></controller></devices></domain>`) {
			t.Fatalf("%s was marked", model)
		}
	}
	if !scsiControllersWithoutModel(`<domain><devices><disk type="file" device="disk" bus="scsi"></disk><controller type="scsi"></controller></devices></domain>`) {
		t.Fatal("disk bus beside an untyped SCSI controller was not marked")
	}
	if scsiControllersWithoutModel("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if scsiControllersWithoutModel("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingSCSIControllerModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSCSIControllerModel": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingscsicontrollermodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 SCSI 控制器型号", "scsi", "model", "不改控制器", "data-tip", "磁盘总线不是 virtio"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingscsicontrollermodel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有 SCSI 控制器") {
		t.Fatal("empty data rendered the missing notice")
	}
}
