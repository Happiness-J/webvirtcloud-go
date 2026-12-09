package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutPort(t *testing.T) {
	if controllersWithoutPort(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	if controllersWithoutPort(`<domain><devices><controller type="pci" index="0" model="pcie-root-port"><target/></controller></devices></domain>`) != nil {
		t.Fatal("omitted port was marked")
	}
	if controllersWithoutPort(`<domain><devices><controller type="pci" index="0" model="pcie-root"><target busNr=""/></controller></devices></domain>`) != nil {
		t.Fatal("busNr without port was marked")
	}
	if controllersWithoutPort(`<domain><devices><controller type="pci" index="0" model="pcie-root"><target chassis=""/></controller></devices></domain>`) != nil {
		t.Fatal("chassis without port was marked")
	}
	if controllersWithoutPort(`<domain><devices><controller type="pci" index="0" model="pcie-root"></controller></devices></domain>`) != nil {
		t.Fatal("controller without a target was marked")
	}
	blank := controllersWithoutPort(`<domain><devices><controller type="pci" index="0"><target port=""/></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "pci" || blank[0].Index != "0" {
		t.Fatalf("empty port: %+v", blank)
	}
	empty := controllersWithoutPort(`<domain><devices><controller type="pci" index="1" model="pcie-root-port"><target port="  "/></controller></devices></domain>`)
	if len(empty) != 1 || empty[0].Type != "pci" || empty[0].Index != "1" {
		t.Fatalf("blank port: %+v", empty)
	}
	bad := controllersWithoutPort(`<domain><devices><controller type="pci" index="2"><target port="wide"/></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Index != "2" {
		t.Fatalf("non-integer: %+v", bad)
	}
	negative := controllersWithoutPort(`<domain><devices><controller type="pci"><target port="-1"/></controller></devices></domain>`)
	if len(negative) != 1 || negative[0].Type != "pci" || negative[0].Index != "" {
		t.Fatalf("negative: %+v", negative)
	}
	high := controllersWithoutPort(`<domain><devices><controller type="pci" index="3"><target port="256"/></controller></devices></domain>`)
	if len(high) != 1 || high[0].Index != "3" {
		t.Fatalf("above 255: %+v", high)
	}
	hexHigh := controllersWithoutPort(`<domain><devices><controller type="PCI" index="4"><target port="0x100"/></controller></devices></domain>`)
	if len(hexHigh) != 1 || hexHigh[0].Type != "PCI" || hexHigh[0].Index != "4" {
		t.Fatalf("hex above 255: %+v", hexHigh)
	}
	bareHex := controllersWithoutPort(`<domain><devices><controller type="pci" index="5"><target port="0x"/></controller></devices></domain>`)
	if len(bareHex) != 1 || bareHex[0].Index != "5" {
		t.Fatalf("bare hex: %+v", bareHex)
	}
	for _, value := range []string{"0", "1", "255", " 42 ", "0x0", "0xFF", "0xff"} {
		if controllersWithoutPort(`<domain><devices><controller type="pci" index="0" model="pcie-root-port"><target port="`+value+`"/></controller></devices></domain>`) != nil {
			t.Fatalf("valid port %q was marked", value)
		}
	}
	if controllersWithoutPort(`<domain><devices><controller type="scsi" index="0"><target port=""/></controller><controller type="usb" index="1" model=""><target port="no"/></controller></devices></domain>`) != nil {
		t.Fatal("non-pci controller was marked")
	}
	mixed := controllersWithoutPort(`<domain><devices><controller type="pci" index="0" model=""><target port="1"/></controller><controller type="pci" index="1"><target port="wide"/></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "pci" || mixed[0].Index != "1" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if controllersWithoutPort(`<domain><devices><controller type="pci" index="0"><target port="0" busNr=""/></controller></devices></domain>`) != nil {
		t.Fatal("blank busNr with a valid port was marked")
	}
	if controllersWithoutPort(`<domain`) != nil {
		t.Fatal("unreadable definition was marked")
	}
	if controllersWithoutPort("   ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingControllerPort(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerPort": []missingControllerPort{{Type: "pci", Index: "0"}, {Type: "PCI"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerport", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器端口", "port", "0 到 255", "不改控制器", "data-tip", "没有写明控制器总线号", "pci", "0", "PCI"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "chassis") {
		t.Fatalf("port notice mentioned chassis: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerport", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "端口已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
