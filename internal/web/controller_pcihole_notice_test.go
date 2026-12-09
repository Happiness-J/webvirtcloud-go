package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutPCIHole(t *testing.T) {
	if controllersWithoutPCIHole(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	if controllersWithoutPCIHole(`<domain><devices><controller type="pci" index="0" model="pcie-root"></controller></devices></domain>`) != nil {
		t.Fatal("omitted pcihole64 was marked")
	}
	blank := controllersWithoutPCIHole(`<domain><devices><controller type="pci" index="0"><pcihole64/></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "pci" || blank[0].Index != "0" {
		t.Fatalf("empty size: %+v", blank)
	}
	empty := controllersWithoutPCIHole(`<domain><devices><controller type="pci" index="1" model="pcie-root"><pcihole64 size=""/></controller></devices></domain>`)
	if len(empty) != 1 || empty[0].Type != "pci" || empty[0].Index != "1" {
		t.Fatalf("blank size: %+v", empty)
	}
	padded := controllersWithoutPCIHole(`<domain><devices><controller type="PCI" index="2"><pcihole64 size="  "/></controller></devices></domain>`)
	if len(padded) != 1 || padded[0].Type != "PCI" || padded[0].Index != "2" {
		t.Fatalf("padded blank: %+v", padded)
	}
	zero := controllersWithoutPCIHole(`<domain><devices><controller type="pci" index="3"><pcihole64 size="0"/></controller></devices></domain>`)
	if len(zero) != 1 || zero[0].Index != "3" {
		t.Fatalf("zero: %+v", zero)
	}
	bad := controllersWithoutPCIHole(`<domain><devices><controller type="pci" index="4"><pcihole64 size="large"/></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Index != "4" {
		t.Fatalf("non-integer: %+v", bad)
	}
	negative := controllersWithoutPCIHole(`<domain><devices><controller type="pci"><pcihole64 size="-1"/></controller></devices></domain>`)
	if len(negative) != 1 || negative[0].Type != "pci" || negative[0].Index != "" {
		t.Fatalf("negative: %+v", negative)
	}
	for _, value := range []string{"1", "512", " 1048576 "} {
		if controllersWithoutPCIHole(`<domain><devices><controller type="pci" index="0" model="pcie-root"><pcihole64 size="`+value+`"/></controller></devices></domain>`) != nil {
			t.Fatalf("positive size %q was marked", value)
		}
	}
	if controllersWithoutPCIHole(`<domain><devices><controller type="scsi" index="0"><pcihole64 size=""/></controller><controller type="usb" index="1" model=""><pcihole64 size="no"/></controller></devices></domain>`) != nil {
		t.Fatal("non-pci controllers were marked")
	}
	mixed := controllersWithoutPCIHole(`<domain><devices><controller type="pci" index="0" model=""><pcihole64 size="512"/></controller><controller type="pci" index="1"><pcihole64 size="wide"/></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "pci" || mixed[0].Index != "1" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if controllersWithoutPCIHole(`<domain><devices><controller type="pci" index="0" model=""></controller></devices></domain>`) != nil {
		t.Fatal("blank model without pcihole64 was marked")
	}
	if controllersWithoutPCIHole("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if controllersWithoutPCIHole("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingControllerPCIHole(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerPCIHoles": []missingControllerPCIHole{{Type: "pci", Index: "0"}, {Type: "PCI"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerpcihole", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器 PCI 孔", "pcihole64", "size", "正整数", "不改控制器", "data-tip", "没有写明控制器型号", "pci", "0", "PCI"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerpcihole", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "PCI 孔已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
