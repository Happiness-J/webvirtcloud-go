package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutQueues(t *testing.T) {
	if controllersWithoutQueues(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	if controllersWithoutQueues(`<domain><devices><controller type="scsi" index="0" model="virtio-scsi"></controller></devices></domain>`) != nil {
		t.Fatal("controller without a driver was marked")
	}
	if controllersWithoutQueues(`<domain><devices><controller type="scsi" index="0"><driver name="qemu"></driver></controller></devices></domain>`) != nil {
		t.Fatal("omitted queues was marked")
	}
	got := controllersWithoutQueues(`<domain><devices><controller type="scsi" index="0" model="virtio-scsi"><driver name="qemu" queues=""></driver></controller></devices></domain>`)
	if len(got) != 1 || got[0].Type != "scsi" || got[0].Index != "0" {
		t.Fatalf("empty queues: %+v", got)
	}
	blank := controllersWithoutQueues(`<domain><devices><controller type="virtio-serial" index="1"><driver queues="  "></driver></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "virtio-serial" || blank[0].Index != "1" {
		t.Fatalf("blank queues: %+v", blank)
	}
	bad := controllersWithoutQueues(`<domain><devices><controller type="scsi" index="2"><driver queues="0"></driver></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Index != "2" {
		t.Fatalf("zero queues: %+v", bad)
	}
	text := controllersWithoutQueues(`<domain><devices><controller type="virtio-serial" index="3"><driver queues="many"></driver></controller></devices></domain>`)
	if len(text) != 1 || text[0].Type != "virtio-serial" || text[0].Index != "3" {
		t.Fatalf("non-numeric queues: %+v", text)
	}
	if controllersWithoutQueues(`<domain><devices><controller type="scsi" index="0"><driver queues="4"></driver></controller><controller type="virtio-serial" index="1"><driver queues=" 8 "></driver></controller></devices></domain>`) != nil {
		t.Fatal("positive queues were marked")
	}
	if controllersWithoutQueues(`<domain><devices><controller type="usb" index="0"><driver queues=""></driver></controller><controller type="pci" index="1"><driver queues="no"></driver></controller></devices></domain>`) != nil {
		t.Fatal("other controller types were marked")
	}
	mixed := controllersWithoutQueues(`<domain><devices><controller type="scsi" index="0"><driver queues="1"></driver></controller><controller type="scsi" index="1"><driver name="qemu"></driver></controller><controller type="virtio-serial" index="2"><driver queues=""></driver></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "virtio-serial" || mixed[0].Index != "2" {
		t.Fatalf("one invalid queue count: %+v", mixed)
	}
	if controllersWithoutQueues("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if controllersWithoutQueues("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingControllerQueues(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerQueues": []missingControllerQueues{{Type: "scsi", Index: "0"}, {Type: "virtio-serial"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerqueues", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器队列", "queues", "不改控制器", "data-tip", "没有写明 SCSI 控制器型号", "scsi", "virtio-serial", "0"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerqueues", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些控制器已有 driver") {
		t.Fatal("empty data rendered the missing notice")
	}
}
