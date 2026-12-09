package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutSpeed(t *testing.T) {
	if controllersWithoutSpeed(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	if controllersWithoutSpeed(`<domain><devices><controller type="pci" index="0" model="pcie-root-port"><target/></controller></devices></domain>`) != nil {
		t.Fatal("omitted speed was marked")
	}
	if controllersWithoutSpeed(`<domain><devices><controller type="pci" index="" model="pcie-root"><target/></controller></devices></domain>`) != nil {
		t.Fatal("blank controller index without speed was marked")
	}
	if controllersWithoutSpeed(`<domain><devices><controller type="pci" index="0" model="pcie-root"><target hotplug="on"/></controller></devices></domain>`) != nil {
		t.Fatal("hotplug without speed was marked")
	}
	if controllersWithoutSpeed(`<domain><devices><controller type="pci" index="0" model="pcie-root"></controller></devices></domain>`) != nil {
		t.Fatal("controller without a target was marked")
	}
	blank := controllersWithoutSpeed(`<domain><devices><controller type="pci" index="0"><target speed=""/></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "pci" || blank[0].Index != "0" {
		t.Fatalf("empty speed: %+v", blank)
	}
	empty := controllersWithoutSpeed(`<domain><devices><controller type="pci" index="1" model="pcie-root-port"><target speed="  "/></controller></devices></domain>`)
	if len(empty) != 1 || empty[0].Type != "pci" || empty[0].Index != "1" {
		t.Fatalf("blank speed: %+v", empty)
	}
	bad := controllersWithoutSpeed(`<domain><devices><controller type="pci" index="2"><target speed="maybe"/></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Index != "2" {
		t.Fatalf("unknown speed: %+v", bad)
	}
	gen3 := controllersWithoutSpeed(`<domain><devices><controller type="pci"><target speed="8.0"/></controller></devices></domain>`)
	if len(gen3) != 1 || gen3[0].Type != "pci" || gen3[0].Index != "" {
		t.Fatalf("decimal form: %+v", gen3)
	}
	for _, value := range []string{"2.5", "5", "8", "16", "32", "64", " 16 "} {
		if controllersWithoutSpeed(`<domain><devices><controller type="pci" index="0" model="pcie-root-port"><target speed="`+value+`"/></controller></devices></domain>`) != nil {
			t.Fatalf("valid speed %q was marked", value)
		}
	}
	if controllersWithoutSpeed(`<domain><devices><controller type="scsi" index="0"><target speed=""/></controller><controller type="usb" index="1" model=""><target speed="no"/></controller></devices></domain>`) != nil {
		t.Fatal("non-pci controller was marked")
	}
	mixed := controllersWithoutSpeed(`<domain><devices><controller type="pci" index="0" model=""><target speed="8"/></controller><controller type="PCI" index="1"><target speed="fast"/></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "PCI" || mixed[0].Index != "1" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if controllersWithoutSpeed(`<domain><devices><controller type="pci" index=""><target speed="2.5"/></controller></devices></domain>`) != nil {
		t.Fatal("blank controller index with a valid speed was marked")
	}
	if controllersWithoutSpeed(`<domain`) != nil {
		t.Fatal("unreadable definition was marked")
	}
	if controllersWithoutSpeed("   ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingControllerSpeed(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerSpeed": []missingControllerSpeed{{Type: "pci", Index: "0"}, {Type: "PCI"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerspeed", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器链路速率", "2.5", "64", "不改控制器", "data-tip", "没有写明控制器热插拔", "pci", "0", "PCI"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "hotplug") {
		t.Fatalf("speed notice mentioned hotplug: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerspeed", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "链路速率已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
