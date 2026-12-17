package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVirtioSerialControllersWithoutPorts(t *testing.T) {
	if virtioSerialControllersWithoutPorts(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no controller")
	}
	if virtioSerialControllersWithoutPorts(`<domain><devices><controller type="virtio-serial" index="0"></controller></devices></domain>`) != nil {
		t.Fatal("omitted ports")
	}
	if virtioSerialControllersWithoutPorts(`<domain><devices><controller type="pci" index="0" ports=""><target port=""></target></controller></devices></domain>`) != nil {
		t.Fatal("pci controller port")
	}
	if virtioSerialControllersWithoutPorts(`<domain><devices><controller type="usb" index="1" ports=""></controller></devices></domain>`) != nil {
		t.Fatal("usb controller ports")
	}
	got := virtioSerialControllersWithoutPorts(`<domain><devices><controller type="virtio-serial" index="0" ports=""></controller></devices></domain>`)
	if len(got) != 1 || got[0].Type != "virtio-serial" || got[0].Index != "0" {
		t.Fatalf("empty ports: %+v", got)
	}
	blank := virtioSerialControllersWithoutPorts(`<domain><devices><controller type="virtio-serial" index="1" ports="  "></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "virtio-serial" || blank[0].Index != "1" {
		t.Fatalf("blank ports: %+v", blank)
	}
	bad := virtioSerialControllersWithoutPorts(`<domain><devices><controller type="virtio-serial" index="2" ports="many"></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Index != "2" {
		t.Fatalf("text ports: %+v", bad)
	}
	negative := virtioSerialControllersWithoutPorts(`<domain><devices><controller type="virtio-serial" index="3" ports="-1"></controller></devices></domain>`)
	if len(negative) != 1 || negative[0].Index != "3" {
		t.Fatalf("negative ports: %+v", negative)
	}
	hex := virtioSerialControllersWithoutPorts(`<domain><devices><controller type="virtio-serial" index="4" ports="0x8"></controller></devices></domain>`)
	if len(hex) != 1 || hex[0].Index != "4" {
		t.Fatalf("hex ports: %+v", hex)
	}
	sign := virtioSerialControllersWithoutPorts(`<domain><devices><controller type="virtio-serial" index="5" ports="+1"></controller></devices></domain>`)
	if len(sign) != 1 || sign[0].Index != "5" {
		t.Fatalf("signed ports: %+v", sign)
	}
	nested := virtioSerialControllersWithoutPorts(`<domain><devices><controller type="virtio-serial" index="6"><target ports="bad"></target></controller></devices></domain>`)
	if nested != nil {
		t.Fatalf("nested ports: %+v", nested)
	}
	outside := virtioSerialControllersWithoutPorts(`<domain><controller type="virtio-serial" index="7" ports=""></controller><devices></devices></domain>`)
	if outside != nil {
		t.Fatalf("controller outside devices: %+v", outside)
	}
	for _, ports := range []string{"0", "1", " 8 ", "31"} {
		if virtioSerialControllersWithoutPorts(`<domain><devices><controller type="virtio-serial" index="0" ports="`+ports+`"></controller></devices></domain>`) != nil {
			t.Fatalf("valid ports %q were marked", ports)
		}
	}
	mixed := virtioSerialControllersWithoutPorts(`<domain><devices><controller type="virtio-serial" index="0" ports="16"></controller><controller type="pci" index="1" ports=""></controller><controller type=" VIRTIO-SERIAL " index="2" ports=""></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "VIRTIO-SERIAL" || mixed[0].Index != "2" {
		t.Fatalf("mixed: %+v", mixed)
	}
	untyped := virtioSerialControllersWithoutPorts(`<domain><devices><controller ports=""></controller></devices></domain>`)
	if untyped != nil {
		t.Fatalf("controller without type: %+v", untyped)
	}
	if virtioSerialControllersWithoutPorts("<not") != nil {
		t.Fatal("unreadable definition")
	}
	if virtioSerialControllersWithoutPorts("  ") != nil {
		t.Fatal("blank definition")
	}
}

func TestVMDetailRendersMissingVirtioSerialControllerPorts(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVirtioSerialControllerPorts": []missingVirtioSerialControllerPorts{{Type: "virtio-serial", Index: "0"}, {Index: "2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvirtioserialcontrollerports", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 virtio 串口控制器端口数", "virtio-serial", "ports", "不显示端口数", "不改控制器", "data-tip", "没有写明控制器端口", "0", "未写类型", "2"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvirtioserialcontrollerports", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 virtio 串口控制器已填写 ports") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 ports，不是 virtio-serial，没有控制器，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
