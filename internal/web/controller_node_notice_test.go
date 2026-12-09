package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutNode(t *testing.T) {
	if controllersWithoutNode(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	if controllersWithoutNode(`<domain><devices><controller type="pci" index="0"><target/></controller></devices></domain>`) != nil {
		t.Fatal("omitted node was marked")
	}
	if controllersWithoutNode(`<domain><devices><controller type="pci" index=""></controller></devices></domain>`) != nil {
		t.Fatal("blank index without node was marked")
	}
	if controllersWithoutNode(`<domain><devices><controller type="pci" index="0"><target hotplug=""/></controller></devices></domain>`) != nil {
		t.Fatal("hotplug without node was marked")
	}
	if controllersWithoutNode(`<domain><devices><controller type="pci" index="0"></controller></devices></domain>`) != nil {
		t.Fatal("controller without a target was marked")
	}
	blank := controllersWithoutNode(`<domain><devices><controller type="pci" index="0"><target><node></node></target></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "pci" || blank[0].Index != "0" {
		t.Fatalf("empty node: %+v", blank)
	}
	empty := controllersWithoutNode(`<domain><devices><controller type="pci" index="1"><target><node>  </node></target></controller></devices></domain>`)
	if len(empty) != 1 || empty[0].Type != "pci" || empty[0].Index != "1" {
		t.Fatalf("blank node: %+v", empty)
	}
	bad := controllersWithoutNode(`<domain><devices><controller type="pci" index="2"><target><node>maybe</node></target></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Index != "2" {
		t.Fatalf("unknown node: %+v", bad)
	}
	negative := controllersWithoutNode(`<domain><devices><controller type="PCI" index="3"><target><node>-1</node></target></controller></devices></domain>`)
	if len(negative) != 1 || negative[0].Type != "PCI" || negative[0].Index != "3" {
		t.Fatalf("negative node was not marked: %+v", negative)
	}
	signed := controllersWithoutNode(`<domain><devices><controller type="pci" index="4"><target><node>+0</node></target></controller></devices></domain>`)
	if len(signed) != 1 || signed[0].Index != "4" {
		t.Fatalf("signed node was not marked: %+v", signed)
	}
	for _, value := range []string{"0", "1", "255", " 0 ", "18446744073709551615"} {
		if controllersWithoutNode(`<domain><devices><controller type="pci" index="0"><target><node>`+value+`</node></target></controller></devices></domain>`) != nil {
			t.Fatalf("valid node %q was marked", value)
		}
	}
	if controllersWithoutNode(`<domain><devices><controller type="scsi" index="0"><target><node></node></target></controller><controller type="usb" index="1"><target><node>no</node></target></controller></devices></domain>`) != nil {
		t.Fatal("non-pci controller was marked")
	}
	mixed := controllersWithoutNode(`<domain><devices><controller type="pci" index=""><target><node>0</node></target></controller><controller type="pci" index="1"><target><node>maybe</node></target></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "pci" || mixed[0].Index != "1" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if controllersWithoutNode(`<domain><devices><controller type="pci" index=""><target><node>1</node></target></controller></devices></domain>`) != nil {
		t.Fatal("blank index with a valid node was marked")
	}
	if controllersWithoutNode(`<domain`) != nil {
		t.Fatal("unreadable definition was marked")
	}
	if controllersWithoutNode("   ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingControllerNode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerNode": []missingControllerNode{{Type: "pci", Index: "0"}, {Type: "PCI"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollernode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器节点", "node", "非负整数", "不改控制器", "data-tip", "没有写明控制器索引", "pci", "0", "PCI"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "hotplug") || strings.Contains(body, "memReserve") {
		t.Fatalf("node notice mentioned another field: %s", body)
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollernode", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "节点已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
