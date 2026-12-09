package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutChassis(t *testing.T) {
	if controllersWithoutChassis(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	if controllersWithoutChassis(`<domain><devices><controller type="pci" index="0" model="pcie-root-port"><target/></controller></devices></domain>`) != nil {
		t.Fatal("omitted chassis was marked")
	}
	if controllersWithoutChassis(`<domain><devices><controller type="pci" index="0" model="pcie-root"><target chassisNr=""/></controller></devices></domain>`) != nil {
		t.Fatal("chassis number without chassis was marked")
	}
	if controllersWithoutChassis(`<domain><devices><controller type="pci" index="0" model="pcie-root"></controller></devices></domain>`) != nil {
		t.Fatal("controller without a target was marked")
	}
	blank := controllersWithoutChassis(`<domain><devices><controller type="pci" index="0"><target chassis=""/></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "pci" || blank[0].Index != "0" {
		t.Fatalf("empty chassis: %+v", blank)
	}
	empty := controllersWithoutChassis(`<domain><devices><controller type="pci" index="1" model="pcie-root-port"><target chassis="  "/></controller></devices></domain>`)
	if len(empty) != 1 || empty[0].Type != "pci" || empty[0].Index != "1" {
		t.Fatalf("blank chassis: %+v", empty)
	}
	bad := controllersWithoutChassis(`<domain><devices><controller type="pci" index="2"><target chassis="wide"/></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Index != "2" {
		t.Fatalf("non-integer: %+v", bad)
	}
	negative := controllersWithoutChassis(`<domain><devices><controller type="pci"><target chassis="-1"/></controller></devices></domain>`)
	if len(negative) != 1 || negative[0].Type != "pci" || negative[0].Index != "" {
		t.Fatalf("negative: %+v", negative)
	}
	high := controllersWithoutChassis(`<domain><devices><controller type="pci" index="3"><target chassis="256"/></controller></devices></domain>`)
	if len(high) != 1 || high[0].Index != "3" {
		t.Fatalf("above 255: %+v", high)
	}
	hexHigh := controllersWithoutChassis(`<domain><devices><controller type="PCI" index="4"><target chassis="0x100"/></controller></devices></domain>`)
	if len(hexHigh) != 1 || hexHigh[0].Type != "PCI" || hexHigh[0].Index != "4" {
		t.Fatalf("hex above 255: %+v", hexHigh)
	}
	bareHex := controllersWithoutChassis(`<domain><devices><controller type="pci" index="5"><target chassis="0x"/></controller></devices></domain>`)
	if len(bareHex) != 1 || bareHex[0].Index != "5" {
		t.Fatalf("bare hex: %+v", bareHex)
	}
	for _, value := range []string{"0", "1", "255", " 42 ", "0x0", "0xFF", "0xff"} {
		if controllersWithoutChassis(`<domain><devices><controller type="pci" index="0" model="pcie-root-port"><target chassis="`+value+`"/></controller></devices></domain>`) != nil {
			t.Fatalf("valid chassis %q was marked", value)
		}
	}
	if controllersWithoutChassis(`<domain><devices><controller type="scsi" index="0"><target chassis=""/></controller><controller type="usb" index="1" model=""><target chassis="no"/></controller></devices></domain>`) != nil {
		t.Fatal("non-pci controllers were marked")
	}
	mixed := controllersWithoutChassis(`<domain><devices><controller type="pci" index="0" model=""><target chassis="1"/></controller><controller type="pci" index="1"><target chassis="wide"/></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "pci" || mixed[0].Index != "1" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if controllersWithoutChassis(`<domain><devices><controller type="pci" index="0" model=""></controller></devices></domain>`) != nil {
		t.Fatal("blank model without chassis was marked")
	}
	if controllersWithoutChassis("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if controllersWithoutChassis("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingControllerChassis(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerChassis": []missingControllerChassis{{Type: "pci", Index: "0"}, {Type: "PCI"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerchassis", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器机箱", "chassis", "0 到 255", "不改控制器", "data-tip", "没有写明控制器机箱号", "pci", "0", "PCI"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "chassisNr") {
		t.Fatalf("chassis notice mentioned chassisNr: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerchassis", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "机箱已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
