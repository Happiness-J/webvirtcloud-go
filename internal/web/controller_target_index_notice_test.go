package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutTargetIndex(t *testing.T) {
	if controllersWithoutTargetIndex(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	if controllersWithoutTargetIndex(`<domain><devices><controller type="pci" index="0" model="pcie-root-port"><target/></controller></devices></domain>`) != nil {
		t.Fatal("omitted target index was marked")
	}
	if controllersWithoutTargetIndex(`<domain><devices><controller type="pci" index="" model="pcie-root"><target/></controller></devices></domain>`) != nil {
		t.Fatal("blank controller index without a target index was marked")
	}
	if controllersWithoutTargetIndex(`<domain><devices><controller type="pci" index="0" model="pcie-root"><target busNr=""/></controller></devices></domain>`) != nil {
		t.Fatal("busNr without a target index was marked")
	}
	if controllersWithoutTargetIndex(`<domain><devices><controller type="pci" index="0" model="pcie-root"></controller></devices></domain>`) != nil {
		t.Fatal("controller without a target was marked")
	}
	blank := controllersWithoutTargetIndex(`<domain><devices><controller type="pci" index="0"><target index=""/></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "pci" || blank[0].Index != "0" {
		t.Fatalf("empty target index: %+v", blank)
	}
	empty := controllersWithoutTargetIndex(`<domain><devices><controller type="pci" index="1" model="pcie-root-port"><target index="  "/></controller></devices></domain>`)
	if len(empty) != 1 || empty[0].Type != "pci" || empty[0].Index != "1" {
		t.Fatalf("blank target index: %+v", empty)
	}
	bad := controllersWithoutTargetIndex(`<domain><devices><controller type="pci" index="2"><target index="wide"/></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Index != "2" {
		t.Fatalf("non-integer: %+v", bad)
	}
	negative := controllersWithoutTargetIndex(`<domain><devices><controller type="pci"><target index="-1"/></controller></devices></domain>`)
	if len(negative) != 1 || negative[0].Type != "pci" || negative[0].Index != "" {
		t.Fatalf("negative: %+v", negative)
	}
	high := controllersWithoutTargetIndex(`<domain><devices><controller type="pci" index="3"><target index="256"/></controller></devices></domain>`)
	if len(high) != 1 || high[0].Index != "3" {
		t.Fatalf("above 255: %+v", high)
	}
	hexHigh := controllersWithoutTargetIndex(`<domain><devices><controller type="PCI" index="4"><target index="0x100"/></controller></devices></domain>`)
	if len(hexHigh) != 1 || hexHigh[0].Type != "PCI" || hexHigh[0].Index != "4" {
		t.Fatalf("hex above 255: %+v", hexHigh)
	}
	bareHex := controllersWithoutTargetIndex(`<domain><devices><controller type="pci" index="5"><target index="0x"/></controller></devices></domain>`)
	if len(bareHex) != 1 || bareHex[0].Index != "5" {
		t.Fatalf("bare hex: %+v", bareHex)
	}
	for _, value := range []string{"0", "1", "255", " 42 ", "0x0", "0xFF", "0xff"} {
		if controllersWithoutTargetIndex(`<domain><devices><controller type="pci" index="0" model="pcie-root-port"><target index="`+value+`"/></controller></devices></domain>`) != nil {
			t.Fatalf("valid target index %q was marked", value)
		}
	}
	if controllersWithoutTargetIndex(`<domain><devices><controller type="scsi" index="0"><target index=""/></controller><controller type="usb" index="1" model=""><target index="no"/></controller></devices></domain>`) != nil {
		t.Fatal("non-pci controller was marked")
	}
	mixed := controllersWithoutTargetIndex(`<domain><devices><controller type="pci" index="0" model=""><target index="1"/></controller><controller type="pci" index="1"><target index="wide"/></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "pci" || mixed[0].Index != "1" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if controllersWithoutTargetIndex(`<domain><devices><controller type="pci" index=""><target index="0"/></controller></devices></domain>`) != nil {
		t.Fatal("blank controller index with a valid target index was marked")
	}
	if controllersWithoutTargetIndex(`<domain`) != nil {
		t.Fatal("unreadable definition was marked")
	}
	if controllersWithoutTargetIndex("   ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingControllerTargetIndex(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerTargetIndex": []missingControllerTargetIndex{{Type: "pci", Index: "0"}, {Type: "PCI"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollertargetindex", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器目标索引", "index", "0 到 255", "不改控制器", "data-tip", "没有写明控制器索引", "pci", "0", "PCI"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "busNr") {
		t.Fatalf("target index notice mentioned busNr: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollertargetindex", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "目标索引已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
