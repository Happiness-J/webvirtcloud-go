package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNVMeControllersWithoutSerial(t *testing.T) {
	if nvmeControllersWithoutSerial(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no controller")
	}
	if nvmeControllersWithoutSerial(`<domain><devices><controller type="nvme" index="0"></controller></devices></domain>`) != nil {
		t.Fatal("omitted serial")
	}
	if nvmeControllersWithoutSerial(`<domain><devices><controller type="pci" index="0"><serial></serial></controller></devices></domain>`) != nil {
		t.Fatal("pci controller serial")
	}
	if nvmeControllersWithoutSerial(`<domain><devices><disk device="disk"><serial></serial></disk><controller type="virtio-serial" index="1" vectors=""></controller></devices></domain>`) != nil {
		t.Fatal("disk or virtio-serial serial")
	}
	got := nvmeControllersWithoutSerial(`<domain><devices><controller type="nvme" index="0"><serial></serial></controller></devices></domain>`)
	if len(got) != 1 || got[0].Type != "nvme" || got[0].Index != "0" {
		t.Fatalf("empty serial: %+v", got)
	}
	blank := nvmeControllersWithoutSerial(`<domain><devices><controller type="nvme" index="1"><serial>  </serial></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "nvme" || blank[0].Index != "1" {
		t.Fatalf("blank serial: %+v", blank)
	}
	bad := nvmeControllersWithoutSerial(`<domain><devices><controller type="nvme" index="2"><serial>bad/id</serial></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Index != "2" {
		t.Fatalf("punctuation serial: %+v", bad)
	}
	nested := nvmeControllersWithoutSerial(`<domain><devices><controller type="nvme" index="3"><target><serial>bad</serial></target></controller><controller type="nvme" index="4"><serial>NVMe 1</serial></controller></devices></domain>`)
	if nested != nil {
		t.Fatalf("nested or valid serial: %+v", nested)
	}
	outside := nvmeControllersWithoutSerial(`<domain><controller type="nvme" index="5"><serial></serial></controller><devices></devices></domain>`)
	if outside != nil {
		t.Fatalf("controller outside devices: %+v", outside)
	}
	for _, serial := range []string{"A", "nvme_1", "SN.1+2-3", "NVMe 01", "  ok  "} {
		if nvmeControllersWithoutSerial(`<domain><devices><controller type="nvme" index="0"><serial>`+serial+`</serial></controller></devices></domain>`) != nil {
			t.Fatalf("valid serial %q was marked", serial)
		}
	}
	mixed := nvmeControllersWithoutSerial(`<domain><devices><controller type="nvme" index="0"><serial>good</serial></controller><controller type="pci" index="1"><serial></serial></controller><controller type=" NVME " index="2"><serial></serial></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "NVME" || mixed[0].Index != "2" {
		t.Fatalf("mixed: %+v", mixed)
	}
	untyped := nvmeControllersWithoutSerial(`<domain><devices><controller index="6"><serial></serial></controller></devices></domain>`)
	if untyped != nil {
		t.Fatalf("controller without type: %+v", untyped)
	}
	attr := nvmeControllersWithoutSerial(`<domain><devices><controller type="nvme" index="7" serial=""></controller></devices></domain>`)
	if attr != nil {
		t.Fatalf("serial attribute: %+v", attr)
	}
	if nvmeControllersWithoutSerial("<not") != nil {
		t.Fatal("unreadable definition")
	}
	if nvmeControllersWithoutSerial("  ") != nil {
		t.Fatal("blank definition")
	}
}

func TestVMDetailRendersMissingNVMeControllerSerial(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNVMeControllerSerials": []missingNVMeControllerSerial{{Type: "nvme", Index: "0"}, {Index: "2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnvmecontrollerserial", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 NVMe 控制器序列号", "nvme", "serial", "不显示序列号", "不改控制器", "data-tip", "没有写明磁盘序列号", "0", "未写类型", "2"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "SN-") {
		t.Fatal("rendered a serial value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnvmecontrollerserial", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 NVMe 控制器已填写 serial") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 serial，不是 nvme，没有控制器，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
