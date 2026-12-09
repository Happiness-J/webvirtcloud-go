package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutDriver(t *testing.T) {
	if controllersWithoutDriver(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	missing := controllersWithoutDriver(`<domain><devices><controller type="scsi" index="0" model="virtio-scsi"></controller></devices></domain>`)
	if len(missing) != 1 || missing[0].Type != "scsi" || missing[0].Index != "0" {
		t.Fatal("controller without a driver was not marked")
	}
	blank := controllersWithoutDriver(`<domain><devices><controller type="usb" index="1"><driver name="  "></driver></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" || blank[0].Index != "1" {
		t.Fatal("blank driver was not marked")
	}
	unnamed := controllersWithoutDriver(`<domain><devices><controller></controller></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" || unnamed[0].Index != "" {
		t.Fatal("controller without type or index was not marked")
	}
	if controllersWithoutDriver(`<domain><devices><controller type="pci" index="0" model="pcie-root"><driver name="vfio"></driver></controller></devices></domain>`) != nil {
		t.Fatal("named driver was marked")
	}
	mixed := controllersWithoutDriver(`<domain><devices><controller type="pci" index="0"><driver name="vfio"></driver></controller><controller type="scsi" index="1" model="virtio-scsi"></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" || mixed[0].Index != "1" {
		t.Fatal("one missing driver among named drivers was not marked")
	}
	if controllersWithoutDriver("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if controllersWithoutDriver("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingControllerDriver(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerDrivers": []missingControllerDriver{{Type: "scsi", Index: "0"}, {Index: "1"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerdriver", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器驱动", "driver", "不改控制器", "data-tip", "没有写明控制器型号", "scsi", "0", "未写类型", "1"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerdriver", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些控制器没有填写 driver name") {
		t.Fatal("empty data rendered the missing notice")
	}
}
