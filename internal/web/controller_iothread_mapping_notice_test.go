package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutIOThreadMapping(t *testing.T) {
	if controllersWithoutIOThreadMapping(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no controller")
	}
	if controllersWithoutIOThreadMapping(`<domain><devices><controller type="scsi" index="0"><driver iothread="1"></driver></controller></devices></domain>`) != nil {
		t.Fatal("driver iothread without mapping")
	}
	if controllersWithoutIOThreadMapping(`<domain><devices><controller type="scsi" index="0"></controller></devices></domain>`) != nil {
		t.Fatal("controller without driver")
	}
	got := controllersWithoutIOThreadMapping(`<domain><devices><controller type="scsi" index="0"><driver iothread="1"><iothreads><iothread id=""></iothread></iothreads></driver></controller></devices></domain>`)
	if len(got) != 1 || got[0].Type != "scsi" || got[0].Index != "0" {
		t.Fatalf("empty thread: %+v", got)
	}
	blank := controllersWithoutIOThreadMapping(`<domain><devices><controller type="virtio-serial" index="1"><driver><iothreads><iothread id="  "></iothread></iothreads></driver></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "virtio-serial" || blank[0].Index != "1" {
		t.Fatalf("blank thread: %+v", blank)
	}
	bad := controllersWithoutIOThreadMapping(`<domain><devices><controller type="usb" index="2"><driver><iothreads><iothread id="fast"></iothread></iothreads></driver></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Type != "usb" || bad[0].Index != "2" {
		t.Fatalf("text thread: %+v", bad)
	}
	negative := controllersWithoutIOThreadMapping(`<domain><devices><controller type="scsi" index="3"><driver><iothreads><iothread id="-1"></iothread></iothreads></driver></controller></devices></domain>`)
	if len(negative) != 1 || negative[0].Type != "scsi" || negative[0].Index != "3" {
		t.Fatalf("negative thread: %+v", negative)
	}
	emptyMap := controllersWithoutIOThreadMapping(`<domain><devices><controller type="scsi" index="4"><driver><iothreads></iothreads></driver></controller></devices></domain>`)
	if len(emptyMap) != 1 || emptyMap[0].Type != "scsi" || emptyMap[0].Index != "4" {
		t.Fatalf("empty mapping: %+v", emptyMap)
	}
	missingThreadID := controllersWithoutIOThreadMapping(`<domain><devices><controller type="scsi" index="5"><driver><iothreads><iothread><queue id="0"></queue></iothread></iothreads></driver></controller></devices></domain>`)
	if len(missingThreadID) != 1 || missingThreadID[0].Index != "5" {
		t.Fatalf("missing thread id: %+v", missingThreadID)
	}
	emptyQueue := controllersWithoutIOThreadMapping(`<domain><devices><controller type="scsi" index="6"><driver><iothreads><iothread id="0"><queue id=""></queue></iothread></iothreads></driver></controller></devices></domain>`)
	if len(emptyQueue) != 1 || emptyQueue[0].Index != "6" {
		t.Fatalf("empty queue: %+v", emptyQueue)
	}
	blankQueue := controllersWithoutIOThreadMapping(`<domain><devices><controller type="scsi" index="7"><driver><iothreads><iothread id="1"><queue id="  "></queue></iothread></iothreads></driver></controller></devices></domain>`)
	if len(blankQueue) != 1 || blankQueue[0].Index != "7" {
		t.Fatalf("blank queue: %+v", blankQueue)
	}
	badQueue := controllersWithoutIOThreadMapping(`<domain><devices><controller type="scsi" index="8"><driver><iothreads><iothread id="1"><queue id="fast"></queue></iothread></iothreads></driver></controller></devices></domain>`)
	if len(badQueue) != 1 || badQueue[0].Index != "8" {
		t.Fatalf("text queue: %+v", badQueue)
	}
	negativeQueue := controllersWithoutIOThreadMapping(`<domain><devices><controller type="scsi" index="9"><driver><iothreads><iothread id="1"><queue id="-1"></queue></iothread></iothreads></driver></controller></devices></domain>`)
	if len(negativeQueue) != 1 || negativeQueue[0].Index != "9" {
		t.Fatalf("negative queue: %+v", negativeQueue)
	}
	missingQueueID := controllersWithoutIOThreadMapping(`<domain><devices><controller type="scsi" index="10"><driver><iothreads><iothread id="0"><queue></queue></iothread></iothreads></driver></controller></devices></domain>`)
	if len(missingQueueID) != 1 || missingQueueID[0].Index != "10" {
		t.Fatalf("missing queue id: %+v", missingQueueID)
	}
	for _, body := range []string{
		`<iothreads><iothread id="0"></iothread></iothreads>`,
		`<iothreads><iothread id=" 8 "></iothread></iothreads>`,
		`<iothreads><iothread id="1"><queue id="0"></queue></iothread></iothreads>`,
		`<iothreads><iothread id="1"><queue id="0"></queue><queue id="2"></queue></iothread><iothread id="0"></iothread></iothreads>`,
	} {
		if controllersWithoutIOThreadMapping(`<domain><devices><controller type="scsi" index="0"><driver iothread="">`+body+`</driver></controller></devices></domain>`) != nil {
			t.Fatalf("valid mapping %s was marked", body)
		}
	}
	mixed := controllersWithoutIOThreadMapping(`<domain><devices><controller type="scsi" index="0"><driver iothread=""><iothreads><iothread id="1"><queue id="0"></queue></iothread></iothreads></driver></controller><controller type="scsi" index="1"><driver iothread="1"></driver></controller><controller type="usb" index="2"><driver><iothreads><iothread id=""></iothread></iothreads></driver></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "usb" || mixed[0].Index != "2" {
		t.Fatalf("mixed: %+v", mixed)
	}
	secondBad := controllersWithoutIOThreadMapping(`<domain><devices><controller type="scsi" index="0"><driver><iothreads><iothread id="1"><queue id="0"></queue></iothread><iothread id="2"><queue id=""></queue></iothread></iothreads></driver></controller></devices></domain>`)
	if len(secondBad) != 1 || secondBad[0].Index != "0" {
		t.Fatalf("later queue: %+v", secondBad)
	}
	if controllersWithoutIOThreadMapping("<not") != nil {
		t.Fatal("unreadable definition")
	}
	if controllersWithoutIOThreadMapping("  ") != nil {
		t.Fatal("blank definition")
	}
}

func TestVMDetailRendersMissingControllerIOThreadMapping(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerIOThreadMappings": []missingControllerIOThreadMapping{{Type: "scsi", Index: "0"}, {Type: "usb"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrolleriothreadmapping", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器 IO 线程映射", "driver iothreads", "不显示编号", "不改控制器", "data-tip", "没有写明控制器驱动 IO 线程", "scsi", "usb", "0"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrolleriothreadmapping", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些控制器已填写 driver iothreads") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 iothreads，没有 driver 元素，没有控制器，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
