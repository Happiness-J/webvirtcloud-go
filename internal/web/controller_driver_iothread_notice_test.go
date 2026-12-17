package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutDriverIOThread(t *testing.T) {
	if controllersWithoutDriverIOThread(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no controller")
	}
	if controllersWithoutDriverIOThread(`<domain><devices><controller type="scsi" index="0"><driver ioeventfd="on"></driver></controller></devices></domain>`) != nil {
		t.Fatal("driver without iothread")
	}
	if controllersWithoutDriverIOThread(`<domain><devices><controller type="scsi" index="0"></controller></devices></domain>`) != nil {
		t.Fatal("controller without driver")
	}
	got := controllersWithoutDriverIOThread(`<domain><devices><controller type="scsi" index="0"><driver ioeventfd="on" iothread=""></driver></controller></devices></domain>`)
	if len(got) != 1 || got[0].Type != "scsi" || got[0].Index != "0" {
		t.Fatalf("empty: %+v", got)
	}
	blank := controllersWithoutDriverIOThread(`<domain><devices><controller type="virtio-serial" index="1"><driver iothread="  "></driver></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "virtio-serial" || blank[0].Index != "1" {
		t.Fatalf("blank: %+v", blank)
	}
	bad := controllersWithoutDriverIOThread(`<domain><devices><controller type="usb" index="2"><driver iothread="fast"></driver></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Type != "usb" || bad[0].Index != "2" {
		t.Fatalf("text: %+v", bad)
	}
	zero := controllersWithoutDriverIOThread(`<domain><devices><controller type="scsi" index="3"><driver iothread="0"></driver></controller></devices></domain>`)
	if len(zero) != 1 || zero[0].Type != "scsi" || zero[0].Index != "3" {
		t.Fatalf("zero: %+v", zero)
	}
	for _, value := range []string{"1", "2", " 8 "} {
		if controllersWithoutDriverIOThread(`<domain><devices><controller type="scsi" index="0"><driver iothread="`+value+`"></driver></controller></devices></domain>`) != nil {
			t.Fatalf("positive iothread %q was marked", value)
		}
	}
	mixed := controllersWithoutDriverIOThread(`<domain><devices><controller type="scsi" index="0"><driver iothread="1" ioeventfd=""></driver></controller><controller type="scsi" index="1"><driver ioeventfd="on"></driver></controller><controller type="usb" index="2"><driver iothread=""></driver></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "usb" || mixed[0].Index != "2" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if controllersWithoutDriverIOThread("<not") != nil {
		t.Fatal("unreadable definition")
	}
	if controllersWithoutDriverIOThread("  ") != nil {
		t.Fatal("blank definition")
	}
}

func TestVMDetailRendersMissingControllerDriverIOThread(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerDriverIOThreads": []missingControllerDriverIOThread{{Type: "scsi", Index: "0"}, {Type: "usb"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerdriveriothread", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器驱动 IO 线程", "driver iothread", "不显示线程号", "不改控制器", "data-tip", "没有写明控制器事件文件描述符", "scsi", "usb", "0"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerdriveriothread", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些控制器已填写 driver iothread") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 iothread，没有 driver 元素，没有控制器，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
