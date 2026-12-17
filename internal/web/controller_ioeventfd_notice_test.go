package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutIOEventFD(t *testing.T) {
	if controllersWithoutIOEventFD(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no controller")
	}
	if controllersWithoutIOEventFD(`<domain><devices><controller type="scsi" index="0"><driver page_per_vq="on"></driver></controller></devices></domain>`) != nil {
		t.Fatal("driver without ioeventfd")
	}
	if controllersWithoutIOEventFD(`<domain><devices><controller type="scsi" index="0"></controller></devices></domain>`) != nil {
		t.Fatal("controller without driver")
	}
	got := controllersWithoutIOEventFD(`<domain><devices><controller type="scsi" index="0"><driver page_per_vq="on" ioeventfd=""></driver></controller></devices></domain>`)
	if len(got) != 1 || got[0].Type != "scsi" || got[0].Index != "0" {
		t.Fatalf("empty: %+v", got)
	}
	blank := controllersWithoutIOEventFD(`<domain><devices><controller type="virtio-serial" index="1"><driver ioeventfd="  "></driver></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "virtio-serial" || blank[0].Index != "1" {
		t.Fatalf("blank: %+v", blank)
	}
	bad := controllersWithoutIOEventFD(`<domain><devices><controller type="usb" index="2"><driver ioeventfd="maybe"></driver></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Type != "usb" || bad[0].Index != "2" {
		t.Fatalf("text: %+v", bad)
	}
	if controllersWithoutIOEventFD(`<domain><devices><controller type="scsi" index="0"><driver ioeventfd="on"></driver></controller><controller type="virtio-serial" index="1"><driver ioeventfd=" OFF "></driver></controller></devices></domain>`) != nil {
		t.Fatal("on and padded off are usable")
	}
	mixed := controllersWithoutIOEventFD(`<domain><devices><controller type="scsi" index="0"><driver ioeventfd="on" page_per_vq=""></driver></controller><controller type="scsi" index="1"><driver page_per_vq="on"></driver></controller><controller type="usb" index="2"><driver ioeventfd=""></driver></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "usb" || mixed[0].Index != "2" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if controllersWithoutIOEventFD("<not") != nil {
		t.Fatal("unreadable definition")
	}
	if controllersWithoutIOEventFD("  ") != nil {
		t.Fatal("blank definition")
	}
}

func TestVMDetailRendersMissingControllerIOEventFD(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerIOEventFDs": []missingControllerIOEventFD{{Type: "scsi", Index: "0"}, {Type: "usb"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerioeventfd", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器事件文件描述符", "driver ioeventfd", "不显示开关", "不改控制器", "data-tip", "没有写明控制器按队列分页", "scsi", "usb", "0"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerioeventfd", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些控制器已填写 driver ioeventfd") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 ioeventfd，没有 driver 元素，没有控制器，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
