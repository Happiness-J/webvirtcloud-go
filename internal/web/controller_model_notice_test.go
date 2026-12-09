package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutModel(t *testing.T) {
	if controllersWithoutModel(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	missing := controllersWithoutModel(`<domain><devices><controller type="pci" index="0"></controller></devices></domain>`)
	if len(missing) != 1 || missing[0].Type != "pci" || missing[0].Index != "0" {
		t.Fatal("pci controller without a model was not marked")
	}
	blank := controllersWithoutModel(`<domain><devices><controller type="sata" index="1" model="  "></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "sata" || blank[0].Index != "1" {
		t.Fatal("blank model was not marked")
	}
	if controllersWithoutModel(`<domain><devices><controller model="pcie-root"></controller></devices></domain>`) != nil {
		t.Fatal("controller without a type was marked")
	}
	if controllersWithoutModel(`<domain><devices><controller type="scsi"></controller><controller type="usb" model="  "></controller></devices></domain>`) != nil {
		t.Fatal("scsi or usb controller was marked by the generic notice")
	}
	if controllersWithoutModel(`<domain><devices><controller type="virtio-serial" index="0" model="virtio-serial"></controller></devices></domain>`) != nil {
		t.Fatal("controller with a model was marked")
	}
	mixed := controllersWithoutModel(`<domain><devices><controller type="ide" index="0" model="piix3-ide"></controller><controller type="pci" index="1"></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "pci" || mixed[0].Index != "1" {
		t.Fatal("one unset model among named models was not marked")
	}
	if controllersWithoutModel("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if controllersWithoutModel("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingControllerModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerModels": []missingControllerModel{{Type: "pci", Index: "0"}, {Type: "sata"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollermodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器型号", "model", "不改控制器", "data-tip", "没有写明 SCSI 控制器型号", "没有写明 USB 控制器型号", "pci", "0", "sata"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollermodel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些控制器没有填写 model") {
		t.Fatal("empty data rendered the missing notice")
	}
}
