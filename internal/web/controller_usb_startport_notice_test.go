package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestUSBControllersWithoutStartPort(t *testing.T) {
	if usbControllersWithoutStartPort(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no controller")
	}
	if usbControllersWithoutStartPort(`<domain><devices><controller type="usb" index="0"></controller></devices></domain>`) != nil {
		t.Fatal("omitted master")
	}
	if usbControllersWithoutStartPort(`<domain><devices><controller type="usb" index="0"><master></master></controller></devices></domain>`) != nil {
		t.Fatal("omitted startport")
	}
	if usbControllersWithoutStartPort(`<domain><devices><controller type="virtio-serial" index="0" ports=""><master startport=""></master></controller></devices></domain>`) != nil {
		t.Fatal("virtio-serial startport")
	}
	got := usbControllersWithoutStartPort(`<domain><devices><controller type="usb" index="0"><master startport=""></master></controller></devices></domain>`)
	if len(got) != 1 || got[0].Type != "usb" || got[0].Index != "0" {
		t.Fatalf("empty startport: %+v", got)
	}
	blank := usbControllersWithoutStartPort(`<domain><devices><controller type="usb" index="1"><master startport="  "></master></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" || blank[0].Index != "1" {
		t.Fatalf("blank startport: %+v", blank)
	}
	bad := usbControllersWithoutStartPort(`<domain><devices><controller type="usb" index="2"><master startport="port"></master></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Index != "2" {
		t.Fatalf("text startport: %+v", bad)
	}
	wide := usbControllersWithoutStartPort(`<domain><devices><controller type="usb" index="3"><master startport="1.2.3.4.5"></master></controller></devices></domain>`)
	if len(wide) != 1 || wide[0].Index != "3" {
		t.Fatalf("too many segments: %+v", wide)
	}
	long := usbControllersWithoutStartPort(`<domain><devices><controller type="usb" index="4"><master startport="1000"></master></controller></devices></domain>`)
	if len(long) != 1 || long[0].Index != "4" {
		t.Fatalf("four digit startport: %+v", long)
	}
	nested := usbControllersWithoutStartPort(`<domain><devices><controller type="usb" index="5"><target><master startport=""></master></target></controller></devices></domain>`)
	if nested != nil {
		t.Fatalf("nested startport: %+v", nested)
	}
	outside := usbControllersWithoutStartPort(`<domain><controller type="usb" index="6"><master startport=""></master></controller><devices></devices></domain>`)
	if outside != nil {
		t.Fatalf("controller outside devices: %+v", outside)
	}
	for _, startport := range []string{"0", "1", " 2 ", "0x1", "1.2", "1.2.3", "0x1.2.0x3.4", "ff.0a"} {
		if usbControllersWithoutStartPort(`<domain><devices><controller type="usb" index="0"><master startport="`+startport+`"></master></controller></devices></domain>`) != nil {
			t.Fatalf("valid startport %q was marked", startport)
		}
	}
	mixed := usbControllersWithoutStartPort(`<domain><devices><controller type="usb" index="0"><master startport="1"></master></controller><controller type="virtio-serial" index="1" ports=""></controller><controller type=" USB " index="2"><master startport=""></master></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "USB" || mixed[0].Index != "2" {
		t.Fatalf("mixed: %+v", mixed)
	}
	untyped := usbControllersWithoutStartPort(`<domain><devices><controller index="7"><master startport=""></master></controller></devices></domain>`)
	if untyped != nil {
		t.Fatalf("controller without type: %+v", untyped)
	}
	attr := usbControllersWithoutStartPort(`<domain><devices><controller type="usb" index="8" startport=""></controller></devices></domain>`)
	if attr != nil {
		t.Fatalf("startport attribute: %+v", attr)
	}
	if usbControllersWithoutStartPort("<not") != nil {
		t.Fatal("unreadable definition")
	}
	if usbControllersWithoutStartPort("  ") != nil {
		t.Fatal("blank definition")
	}
}

func TestVMDetailRendersMissingUSBControllerStartPort(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingUSBControllerStartPorts": []missingUSBControllerStartPort{{Type: "usb", Index: "0"}, {Index: "2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingusbcontrollerstartport", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 控制器起始端口", "usb", "startport", "不显示端口", "不改控制器", "data-tip", "没有写明 virtio 串口控制器端口数", "0", "未写类型", "2"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "1.2.3") {
		t.Fatal("rendered a start port value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingusbcontrollerstartport", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 USB 控制器已填写 master startport") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 startport，不是 usb，没有控制器，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
