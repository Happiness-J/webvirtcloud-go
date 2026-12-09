package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutAddress(t *testing.T) {
	if controllersWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	missing := controllersWithoutAddress(`<domain><devices><controller type="usb" index="0" model="qemu-xhci"></controller></devices></domain>`)
	if len(missing) != 1 || missing[0].Type != "usb" || missing[0].Index != "0" {
		t.Fatal("controller without an address type was not marked")
	}
	blank := controllersWithoutAddress(`<domain><devices><controller type="scsi" index="1"><address type="  "></address></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "scsi" || blank[0].Index != "1" {
		t.Fatal("blank address type was not marked")
	}
	unnamed := controllersWithoutAddress(`<domain><devices><controller></controller></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" || unnamed[0].Index != "" {
		t.Fatal("controller without a type or address was not marked")
	}
	if controllersWithoutAddress(`<domain><devices><controller type="pci" index="0"><address type="pci"></address></controller></devices></domain>`) != nil {
		t.Fatal("controller with an address type was marked")
	}
	mixed := controllersWithoutAddress(`<domain><devices><controller type="sata" index="0"><address type="pci"></address></controller><controller type="virtio-serial" index="0"></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "virtio-serial" {
		t.Fatal("one unset address among addressed controllers was not marked")
	}
	if controllersWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if controllersWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingControllerAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerAddresses": []missingControllerAddress{{Type: "usb", Index: "0"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrolleraddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器地址", "address type", "不改控制器", "data-tip", "没有写明控制器类型", "usb", "0", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrolleraddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些控制器没有填写 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
