package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutBusNr(t *testing.T) {
	if controllersWithoutBusNr(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	if controllersWithoutBusNr(`<domain><devices><controller type="pci" index="0" model="pcie-root-port"><target/></controller></devices></domain>`) != nil {
		t.Fatal("omitted busNr was marked")
	}
	if controllersWithoutBusNr(`<domain><devices><controller type="pci" index="0" model="pcie-root"><target index=""/></controller></devices></domain>`) != nil {
		t.Fatal("index without busNr was marked")
	}
	if controllersWithoutBusNr(`<domain><devices><controller type="pci" index="0" model="pcie-root"><target chassis=""/></controller></devices></domain>`) != nil {
		t.Fatal("chassis without busNr was marked")
	}
	if controllersWithoutBusNr(`<domain><devices><controller type="pci" index="0" model="pcie-root"></controller></devices></domain>`) != nil {
		t.Fatal("controller without a target was marked")
	}
	blank := controllersWithoutBusNr(`<domain><devices><controller type="pci" index="0"><target busNr=""/></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "pci" || blank[0].Index != "0" {
		t.Fatalf("empty busNr: %+v", blank)
	}
	empty := controllersWithoutBusNr(`<domain><devices><controller type="pci" index="1" model="pcie-root-port"><target busNr="  "/></controller></devices></domain>`)
	if len(empty) != 1 || empty[0].Type != "pci" || empty[0].Index != "1" {
		t.Fatalf("blank busNr: %+v", empty)
	}
	bad := controllersWithoutBusNr(`<domain><devices><controller type="pci" index="2"><target busNr="wide"/></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Index != "2" {
		t.Fatalf("non-integer: %+v", bad)
	}
	negative := controllersWithoutBusNr(`<domain><devices><controller type="pci"><target busNr="-1"/></controller></devices></domain>`)
	if len(negative) != 1 || negative[0].Type != "pci" || negative[0].Index != "" {
		t.Fatalf("negative: %+v", negative)
	}
	high := controllersWithoutBusNr(`<domain><devices><controller type="pci" index="3"><target busNr="256"/></controller></devices></domain>`)
	if len(high) != 1 || high[0].Index != "3" {
		t.Fatalf("above 255: %+v", high)
	}
	hexHigh := controllersWithoutBusNr(`<domain><devices><controller type="PCI" index="4"><target busNr="0x100"/></controller></devices></domain>`)
	if len(hexHigh) != 1 || hexHigh[0].Type != "PCI" || hexHigh[0].Index != "4" {
		t.Fatalf("hex above 255: %+v", hexHigh)
	}
	bareHex := controllersWithoutBusNr(`<domain><devices><controller type="pci" index="5"><target busNr="0x"/></controller></devices></domain>`)
	if len(bareHex) != 1 || bareHex[0].Index != "5" {
		t.Fatalf("bare hex: %+v", bareHex)
	}
	for _, value := range []string{"0", "1", "255", " 42 ", "0x0", "0xFF", "0xff"} {
		if controllersWithoutBusNr(`<domain><devices><controller type="pci" index="0" model="pcie-root-port"><target busNr="`+value+`"/></controller></devices></domain>`) != nil {
			t.Fatalf("valid busNr %q was marked", value)
		}
	}
	if controllersWithoutBusNr(`<domain><devices><controller type="scsi" index="0"><target busNr=""/></controller><controller type="usb" index="1" model=""><target busNr="no"/></controller></devices></domain>`) != nil {
		t.Fatal("non-pci controller was marked")
	}
	mixed := controllersWithoutBusNr(`<domain><devices><controller type="pci" index="0" model=""><target busNr="1"/></controller><controller type="pci" index="1"><target busNr="wide"/></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "pci" || mixed[0].Index != "1" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if controllersWithoutBusNr(`<domain><devices><controller type="pci" index="0"><target busNr="0" index=""/></controller></devices></domain>`) != nil {
		t.Fatal("blank index with a valid busNr was marked")
	}
	if controllersWithoutBusNr(`<domain`) != nil {
		t.Fatal("unreadable definition was marked")
	}
	if controllersWithoutBusNr("   ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingControllerBusNr(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerBusNr": []missingControllerBusNr{{Type: "pci", Index: "0"}, {Type: "PCI"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerbusnr", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器总线号", "busNr", "0 到 255", "不改控制器", "data-tip", "没有写明控制器索引", "pci", "0", "PCI"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "chassis") {
		t.Fatalf("bus notice mentioned chassis: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerbusnr", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "总线号已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
