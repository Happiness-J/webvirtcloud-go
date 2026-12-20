package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutCommandsPerLUN(t *testing.T) {
	if controllersWithoutCommandsPerLUN(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no controller")
	}
	if controllersWithoutCommandsPerLUN(`<domain><devices><controller type="scsi" index="0"><driver queues="4"></driver></controller></devices></domain>`) != nil {
		t.Fatal("driver without cmd_per_lun")
	}
	if controllersWithoutCommandsPerLUN(`<domain><devices><controller type="scsi" index="0"></controller></devices></domain>`) != nil {
		t.Fatal("controller without driver")
	}
	got := controllersWithoutCommandsPerLUN(`<domain><devices><controller type="scsi" index="0"><driver queues="4" cmd_per_lun=""></driver></controller></devices></domain>`)
	if len(got) != 1 || got[0].Type != "scsi" || got[0].Index != "0" {
		t.Fatalf("empty: %+v", got)
	}
	blank := controllersWithoutCommandsPerLUN(`<domain><devices><controller type="virtio-serial" index="1"><driver cmd_per_lun="  "></driver></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "virtio-serial" || blank[0].Index != "1" {
		t.Fatalf("blank: %+v", blank)
	}
	bad := controllersWithoutCommandsPerLUN(`<domain><devices><controller type="usb" index="2"><driver cmd_per_lun="-1"></driver></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Type != "usb" || bad[0].Index != "2" {
		t.Fatalf("negative: %+v", bad)
	}
	text := controllersWithoutCommandsPerLUN(`<domain><devices><controller type="pci" index="3"><driver cmd_per_lun="many"></driver></controller></devices></domain>`)
	if len(text) != 1 || text[0].Type != "pci" || text[0].Index != "3" {
		t.Fatalf("text: %+v", text)
	}
	if controllersWithoutCommandsPerLUN(`<domain><devices><controller type="scsi" index="0"><driver cmd_per_lun="0"></driver></controller><controller type="virtio-serial" index="1"><driver cmd_per_lun=" 8 "></driver></controller></devices></domain>`) != nil {
		t.Fatal("zero and padded non-negative integers are usable")
	}
	mixed := controllersWithoutCommandsPerLUN(`<domain><devices><controller type="scsi" index="0"><driver cmd_per_lun="1" queues=""></driver></controller><controller type="scsi" index="1"><driver queues="4"></driver></controller><controller type="usb" index="2"><driver cmd_per_lun=""></driver></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "usb" || mixed[0].Index != "2" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if controllersWithoutCommandsPerLUN("<not") != nil {
		t.Fatal("unreadable definition")
	}
	if controllersWithoutCommandsPerLUN("  ") != nil {
		t.Fatal("blank definition")
	}
}

func TestVMDetailRendersMissingControllerCommandsPerLUN(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerCommandsPerLUN": []missingControllerCommandsPerLUN{{Type: "scsi", Index: "0"}, {Type: "usb"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollercmdperlun", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器每逻辑单元命令数", "cmd_per_lun", "不显示命令数", "不改控制器", "data-tip", "没有写明控制器队列", "scsi", "usb", "0"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollercmdperlun", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些控制器已填写 driver cmd_per_lun") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 cmd_per_lun，没有 driver 元素，没有控制器，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
