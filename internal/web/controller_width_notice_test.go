package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutWidth(t *testing.T) {
	if controllersWithoutWidth(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	if controllersWithoutWidth(`<domain><devices><controller type="pci" index="0" model="pcie-root-port"><target/></controller></devices></domain>`) != nil {
		t.Fatal("omitted width was marked")
	}
	if controllersWithoutWidth(`<domain><devices><controller type="pci" index="" model="pcie-root"><target/></controller></devices></domain>`) != nil {
		t.Fatal("blank controller index without width was marked")
	}
	if controllersWithoutWidth(`<domain><devices><controller type="pci" index="0" model="pcie-root"><target port="0"/></controller></devices></domain>`) != nil {
		t.Fatal("port without width was marked")
	}
	if controllersWithoutWidth(`<domain><devices><controller type="pci" index="0" model="pcie-root"></controller></devices></domain>`) != nil {
		t.Fatal("controller without a target was marked")
	}
	blank := controllersWithoutWidth(`<domain><devices><controller type="pci" index="0"><target width=""/></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "pci" || blank[0].Index != "0" {
		t.Fatalf("empty width: %+v", blank)
	}
	empty := controllersWithoutWidth(`<domain><devices><controller type="pci" index="1" model="pcie-root-port"><target width="  "/></controller></devices></domain>`)
	if len(empty) != 1 || empty[0].Type != "pci" || empty[0].Index != "1" {
		t.Fatalf("blank width: %+v", empty)
	}
	bad := controllersWithoutWidth(`<domain><devices><controller type="pci" index="2"><target width="maybe"/></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Index != "2" {
		t.Fatalf("unknown width: %+v", bad)
	}
	x3 := controllersWithoutWidth(`<domain><devices><controller type="pci"><target width="3"/></controller></devices></domain>`)
	if len(x3) != 1 || x3[0].Type != "pci" || x3[0].Index != "" {
		t.Fatalf("odd width: %+v", x3)
	}
	for _, value := range []string{"1", "2", "4", "8", "16", "32", " 16 "} {
		if controllersWithoutWidth(`<domain><devices><controller type="pci" index="0" model="pcie-root-port"><target width="`+value+`"/></controller></devices></domain>`) != nil {
			t.Fatalf("valid width %q was marked", value)
		}
	}
	if controllersWithoutWidth(`<domain><devices><controller type="scsi" index="0"><target width=""/></controller><controller type="usb" index="1" model=""><target width="no"/></controller></devices></domain>`) != nil {
		t.Fatal("non-pci controller was marked")
	}
	mixed := controllersWithoutWidth(`<domain><devices><controller type="pci" index="0" model=""><target width="8"/></controller><controller type="PCI" index="1"><target width="fast"/></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "PCI" || mixed[0].Index != "1" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if controllersWithoutWidth(`<domain><devices><controller type="pci" index=""><target width="1"/></controller></devices></domain>`) != nil {
		t.Fatal("blank controller index with a valid width was marked")
	}
	if controllersWithoutWidth(`<domain`) != nil {
		t.Fatal("unreadable definition was marked")
	}
	if controllersWithoutWidth("   ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingControllerWidth(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerWidth": []missingControllerWidth{{Type: "pci", Index: "0"}, {Type: "PCI"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerwidth", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器链路宽度", "1、2、4、8、16 或 32", "不改控制器", "data-tip", "没有写明控制器端口", "pci", "0", "PCI"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "port") {
		t.Fatalf("width notice mentioned port: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerwidth", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "链路宽度已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
