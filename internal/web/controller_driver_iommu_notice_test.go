package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutDriverIOMMU(t *testing.T) {
	if controllersWithoutDriverIOMMU(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no controller")
	}
	if controllersWithoutDriverIOMMU(`<domain><devices><controller type="scsi" index="0"><driver max_sectors="8"></driver></controller></devices></domain>`) != nil {
		t.Fatal("driver without iommu")
	}
	if controllersWithoutDriverIOMMU(`<domain><devices><controller type="scsi" index="0"></controller></devices></domain>`) != nil {
		t.Fatal("controller without driver")
	}
	got := controllersWithoutDriverIOMMU(`<domain><devices><controller type="scsi" index="0"><driver max_sectors="8" iommu=""></driver></controller></devices></domain>`)
	if len(got) != 1 || got[0].Type != "scsi" || got[0].Index != "0" {
		t.Fatalf("empty: %+v", got)
	}
	blank := controllersWithoutDriverIOMMU(`<domain><devices><controller type="virtio-serial" index="1"><driver iommu="  "></driver></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "virtio-serial" || blank[0].Index != "1" {
		t.Fatalf("blank: %+v", blank)
	}
	bad := controllersWithoutDriverIOMMU(`<domain><devices><controller type="usb" index="2"><driver iommu="maybe"></driver></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Type != "usb" || bad[0].Index != "2" {
		t.Fatalf("text: %+v", bad)
	}
	if controllersWithoutDriverIOMMU(`<domain><devices><controller type="scsi" index="0"><driver iommu="on"></driver></controller><controller type="virtio-serial" index="1"><driver iommu=" OFF "></driver></controller></devices></domain>`) != nil {
		t.Fatal("on and padded off are usable")
	}
	mixed := controllersWithoutDriverIOMMU(`<domain><devices><controller type="scsi" index="0"><driver iommu="on" max_sectors=""></driver></controller><controller type="scsi" index="1"><driver max_sectors="8"></driver></controller><controller type="usb" index="2"><driver iommu=""></driver></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "usb" || mixed[0].Index != "2" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if controllersWithoutDriverIOMMU("<not") != nil {
		t.Fatal("unreadable definition")
	}
	if controllersWithoutDriverIOMMU("  ") != nil {
		t.Fatal("blank definition")
	}
}

func TestVMDetailRendersMissingControllerDriverIOMMU(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerDriverIOMMUs": []missingControllerDriverIOMMU{{Type: "scsi", Index: "0"}, {Type: "usb"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerdriveriommu", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器驱动 IOMMU", "driver iommu", "不显示开关", "不改控制器", "data-tip", "没有写明控制器扇区上限", "scsi", "usb", "0"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrollerdriveriommu", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些控制器已填写 driver iommu") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 iommu，没有 driver 元素，没有控制器，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
