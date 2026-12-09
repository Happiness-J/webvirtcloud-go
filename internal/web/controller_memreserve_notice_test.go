package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutMemReserve(t *testing.T) {
	if controllersWithoutMemReserve(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	if controllersWithoutMemReserve(`<domain><devices><controller type="pci" index="0"><target/></controller></devices></domain>`) != nil {
		t.Fatal("omitted memReserve was marked")
	}
	if controllersWithoutMemReserve(`<domain><devices><controller type="pci" index=""></controller></devices></domain>`) != nil {
		t.Fatal("blank index without memReserve was marked")
	}
	if controllersWithoutMemReserve(`<domain><devices><controller type="pci" index="0"><pcihole64 size=""/></controller></devices></domain>`) != nil {
		t.Fatal("pci hole without memReserve was marked")
	}
	if controllersWithoutMemReserve(`<domain><devices><controller type="pci" index="0"></controller></devices></domain>`) != nil {
		t.Fatal("controller without a target was marked")
	}
	blank := controllersWithoutMemReserve(`<domain><devices><controller type="pci" index="0"><target memReserve=""/></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "pci" || blank[0].Index != "0" {
		t.Fatalf("empty memReserve: %+v", blank)
	}
	empty := controllersWithoutMemReserve(`<domain><devices><controller type="pci" index="1"><target memReserve="  "/></controller></devices></domain>`)
	if len(empty) != 1 || empty[0].Type != "pci" || empty[0].Index != "1" {
		t.Fatalf("blank memReserve: %+v", empty)
	}
	bad := controllersWithoutMemReserve(`<domain><devices><controller type="pci" index="2"><target memReserve="maybe"/></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Index != "2" {
		t.Fatalf("unknown memReserve: %+v", bad)
	}
	negative := controllersWithoutMemReserve(`<domain><devices><controller type="PCI" index="3"><target memReserve="-1"/></controller></devices></domain>`)
	if len(negative) != 1 || negative[0].Type != "PCI" || negative[0].Index != "3" {
		t.Fatalf("negative memReserve was not marked: %+v", negative)
	}
	signed := controllersWithoutMemReserve(`<domain><devices><controller type="pci" index="4"><target memReserve="+0"/></controller></devices></domain>`)
	if len(signed) != 1 || signed[0].Index != "4" {
		t.Fatalf("signed memReserve was not marked: %+v", signed)
	}
	fraction := controllersWithoutMemReserve(`<domain><devices><controller type="pci" index="5"><target memReserve="1.5"/></controller></devices></domain>`)
	if len(fraction) != 1 || fraction[0].Index != "5" {
		t.Fatalf("fractional memReserve was not marked: %+v", fraction)
	}
	for _, value := range []string{"0", "1", "255", " 0 ", "18446744073709551615"} {
		if controllersWithoutMemReserve(`<domain><devices><controller type="pci" index="0"><target memReserve="`+value+`"/></controller></devices></domain>`) != nil {
			t.Fatalf("valid memReserve %q was marked", value)
		}
	}
	if controllersWithoutMemReserve(`<domain><devices><controller type="scsi" index="0"><target memReserve=""/></controller><controller type="usb" index="1"><target memReserve="no"/></controller></devices></domain>`) != nil {
		t.Fatal("non-pci controller was marked")
	}
	mixed := controllersWithoutMemReserve(`<domain><devices><controller type="pci" index=""><target memReserve="0"/></controller><controller type="pci" index="1"><target memReserve="maybe"/></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "pci" || mixed[0].Index != "1" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if controllersWithoutMemReserve(`<domain><devices><controller type="pci" index=""><target memReserve="1"/></controller></devices></domain>`) != nil {
		t.Fatal("blank index with a valid memReserve was marked")
	}
	if controllersWithoutMemReserve(`<domain`) != nil {
		t.Fatal("unreadable definition was marked")
	}
	if controllersWithoutMemReserve("   ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingControllerMemReserve(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerMemReserve": []missingControllerMemReserve{{Type: "pci", Index: "0"}, {Type: "PCI"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollermemreserve", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器预留内存", "memReserve", "非负整数", "不改控制器", "data-tip", "没有写明控制器 PCI 孔", "pci", "0", "PCI"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "pcihole64") || strings.Contains(body, "node") {
		t.Fatalf("memReserve notice mentioned another field: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollermemreserve", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "预留内存已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
