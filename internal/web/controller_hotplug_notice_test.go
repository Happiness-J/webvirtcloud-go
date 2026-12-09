package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutHotplug(t *testing.T) {
	if controllersWithoutHotplug(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	if controllersWithoutHotplug(`<domain><devices><controller type="pci" index="0" model="pcie-root-port"><target/></controller></devices></domain>`) != nil {
		t.Fatal("omitted hotplug was marked")
	}
	if controllersWithoutHotplug(`<domain><devices><controller type="pci" index="0" model=""></controller></devices></domain>`) != nil {
		t.Fatal("blank model without hotplug was marked")
	}
	if controllersWithoutHotplug(`<domain><devices><controller type="pci" index="0" model="pcie-root"><target port=""/></controller></devices></domain>`) != nil {
		t.Fatal("port without hotplug was marked")
	}
	if controllersWithoutHotplug(`<domain><devices><controller type="pci" index="0" model="pcie-root"></controller></devices></domain>`) != nil {
		t.Fatal("controller without a target was marked")
	}
	blank := controllersWithoutHotplug(`<domain><devices><controller type="pci" index="0"><target hotplug=""/></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "pci" || blank[0].Index != "0" {
		t.Fatalf("empty hotplug: %+v", blank)
	}
	empty := controllersWithoutHotplug(`<domain><devices><controller type="pci" index="1" model="pcie-root-port"><target hotplug="  "/></controller></devices></domain>`)
	if len(empty) != 1 || empty[0].Type != "pci" || empty[0].Index != "1" {
		t.Fatalf("blank hotplug: %+v", empty)
	}
	bad := controllersWithoutHotplug(`<domain><devices><controller type="pci" index="2"><target hotplug="maybe"/></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Index != "2" {
		t.Fatalf("unknown hotplug: %+v", bad)
	}
	yes := controllersWithoutHotplug(`<domain><devices><controller type="PCI" index="3"><target hotplug="yes"/></controller></devices></domain>`)
	if len(yes) != 1 || yes[0].Type != "PCI" || yes[0].Index != "3" {
		t.Fatalf("yes was not marked: %+v", yes)
	}
	for _, value := range []string{"on", "off", "ON", "Off", " on ", " OFF "} {
		if controllersWithoutHotplug(`<domain><devices><controller type="pci" index="0" model="pcie-root-port"><target hotplug="`+value+`"/></controller></devices></domain>`) != nil {
			t.Fatalf("valid hotplug %q was marked", value)
		}
	}
	if controllersWithoutHotplug(`<domain><devices><controller type="scsi" index="0"><target hotplug=""/></controller><controller type="usb" index="1" model=""><target hotplug="no"/></controller></devices></domain>`) != nil {
		t.Fatal("non-pci controller was marked")
	}
	mixed := controllersWithoutHotplug(`<domain><devices><controller type="pci" index="0" model=""><target hotplug="on"/></controller><controller type="pci" index="1"><target hotplug="maybe"/></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "pci" || mixed[0].Index != "1" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if controllersWithoutHotplug(`<domain><devices><controller type="pci" index="0" model=""><target hotplug="off"/></controller></devices></domain>`) != nil {
		t.Fatal("blank model with a valid hotplug was marked")
	}
	if controllersWithoutHotplug(`<domain`) != nil {
		t.Fatal("unreadable definition was marked")
	}
	if controllersWithoutHotplug("   ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingControllerHotplug(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerHotplug": []missingControllerHotplug{{Type: "pci", Index: "0"}, {Type: "PCI"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerhotplug", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器热插拔", "hotplug", "on", "off", "不改控制器", "data-tip", "没有写明控制器型号", "pci", "0", "PCI"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "port") || strings.Contains(body, "chassis") {
		t.Fatalf("hotplug notice mentioned another field: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerhotplug", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "热插拔已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
