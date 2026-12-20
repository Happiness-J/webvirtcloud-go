package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVirtioSerialControllersWithoutVectors(t *testing.T) {
	if virtioSerialControllersWithoutVectors(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no controller")
	}
	if virtioSerialControllersWithoutVectors(`<domain><devices><controller type="virtio-serial" index="0"></controller></devices></domain>`) != nil {
		t.Fatal("omitted vectors")
	}
	if virtioSerialControllersWithoutVectors(`<domain><devices><controller type="pci" index="0" vectors=""><target port=""></target></controller></devices></domain>`) != nil {
		t.Fatal("pci controller port")
	}
	if virtioSerialControllersWithoutVectors(`<domain><devices><controller type="usb" index="1" vectors=""></controller></devices></domain>`) != nil {
		t.Fatal("usb controller vectors")
	}
	got := virtioSerialControllersWithoutVectors(`<domain><devices><controller type="virtio-serial" index="0" vectors=""></controller></devices></domain>`)
	if len(got) != 1 || got[0].Type != "virtio-serial" || got[0].Index != "0" {
		t.Fatalf("empty vectors: %+v", got)
	}
	blank := virtioSerialControllersWithoutVectors(`<domain><devices><controller type="virtio-serial" index="1" vectors="  "></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "virtio-serial" || blank[0].Index != "1" {
		t.Fatalf("blank vectors: %+v", blank)
	}
	bad := virtioSerialControllersWithoutVectors(`<domain><devices><controller type="virtio-serial" index="2" vectors="many"></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Index != "2" {
		t.Fatalf("text vectors: %+v", bad)
	}
	negative := virtioSerialControllersWithoutVectors(`<domain><devices><controller type="virtio-serial" index="3" vectors="-1"></controller></devices></domain>`)
	if len(negative) != 1 || negative[0].Index != "3" {
		t.Fatalf("negative vectors: %+v", negative)
	}
	hex := virtioSerialControllersWithoutVectors(`<domain><devices><controller type="virtio-serial" index="4" vectors="0x8"></controller></devices></domain>`)
	if len(hex) != 1 || hex[0].Index != "4" {
		t.Fatalf("hex vectors: %+v", hex)
	}
	sign := virtioSerialControllersWithoutVectors(`<domain><devices><controller type="virtio-serial" index="5" vectors="+1"></controller></devices></domain>`)
	if len(sign) != 1 || sign[0].Index != "5" {
		t.Fatalf("signed vectors: %+v", sign)
	}
	nested := virtioSerialControllersWithoutVectors(`<domain><devices><controller type="virtio-serial" index="6"><target vectors="bad"></target></controller><controller type="virtio-serial" index="8" ports="bad" vectors="2"></controller></devices></domain>`)
	if nested != nil {
		t.Fatalf("nested or valid vectors: %+v", nested)
	}
	outside := virtioSerialControllersWithoutVectors(`<domain><controller type="virtio-serial" index="7" vectors=""></controller><devices></devices></domain>`)
	if outside != nil {
		t.Fatalf("controller outside devices: %+v", outside)
	}
	for _, vectors := range []string{"0", "1", " 8 ", "31"} {
		if virtioSerialControllersWithoutVectors(`<domain><devices><controller type="virtio-serial" index="0" vectors="`+vectors+`"></controller></devices></domain>`) != nil {
			t.Fatalf("valid vectors %q were marked", vectors)
		}
	}
	mixed := virtioSerialControllersWithoutVectors(`<domain><devices><controller type="virtio-serial" index="0" vectors="16"></controller><controller type="pci" index="1" vectors=""></controller><controller type=" VIRTIO-SERIAL " index="2" vectors=""></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "VIRTIO-SERIAL" || mixed[0].Index != "2" {
		t.Fatalf("mixed: %+v", mixed)
	}
	untyped := virtioSerialControllersWithoutVectors(`<domain><devices><controller vectors=""></controller></devices></domain>`)
	if untyped != nil {
		t.Fatalf("controller without type: %+v", untyped)
	}
	if virtioSerialControllersWithoutVectors("<not") != nil {
		t.Fatal("unreadable definition")
	}
	if virtioSerialControllersWithoutVectors("  ") != nil {
		t.Fatal("blank definition")
	}
}

func TestVMDetailRendersMissingVirtioSerialControllerVectors(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVirtioSerialControllerVectors": []missingVirtioSerialControllerVectors{{Type: "virtio-serial", Index: "0"}, {Index: "2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvirtioserialcontrollervectors", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 virtio 串口控制器向量数", "virtio-serial", "vectors", "不显示向量数", "不改控制器", "data-tip", "没有写明 virtio 串口控制器端口数", "0", "未写类型", "2"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvirtioserialcontrollervectors", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 virtio 串口控制器已填写 vectors") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 vectors，不是 virtio-serial，没有控制器，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
