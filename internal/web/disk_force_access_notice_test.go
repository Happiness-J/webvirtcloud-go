package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutForceAccess(t *testing.T) {
	if disksWithoutForceAccess(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no disks")
	}
	if disksWithoutForceAccess(`<domain><devices><disk device="disk"><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted dpofua")
	}
	if disksWithoutForceAccess(`<domain><devices><disk device="disk"><target dev="vda" removable=""></target></disk></devices></domain>`) != nil {
		t.Fatal("removable is not force access")
	}
	if disksWithoutForceAccess(`<domain><devices><disk device="cdrom"><target dev="sda" dpofua=""></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	got := disksWithoutForceAccess(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"></source><target dev="vda" dpofua=""></target></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" {
		t.Fatalf("empty: %+v", got)
	}
	blank := disksWithoutForceAccess(`<domain><devices><disk device="lun"><source dev="/dev/vdb"></source><target dev="vdb" dpofua="  "></target></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "/dev/vdb" {
		t.Fatalf("blank: %+v", blank)
	}
	other := disksWithoutForceAccess(`<domain><devices><disk device="floppy"><source name="pool/vol"></source><target dev="fda" dpofua="maybe"></target></disk></devices></domain>`)
	if len(other) != 1 || other[0].Target != "fda" || other[0].Source != "pool/vol" {
		t.Fatalf("word: %+v", other)
	}
	untyped := disksWithoutForceAccess(`<domain><devices><disk><target dev="vdc" dpofua="yes"></target></disk></devices></domain>`)
	if len(untyped) != 1 || untyped[0].Target != "vdc" {
		t.Fatalf("omitted kind: %+v", untyped)
	}
	nested := disksWithoutForceAccess(`<domain><devices><disk device="disk"><source file="/images/data.qcow2"></source><target dev="vda" removable="on"><geometry dpofua="bad"></geometry></target></disk><disk device="disk"><target dev="vdb" dpofua="off"></target></disk></devices></domain>`)
	if nested != nil {
		t.Fatalf("nested or valid: %+v", nested)
	}
	outside := disksWithoutForceAccess(`<domain><disk device="disk"><target dev="vda" dpofua=""></target></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatalf("outside devices: %+v", outside)
	}
	otherDevice := disksWithoutForceAccess(`<domain><devices><controller type="virtio-serial" dpofua=""></controller><disk device="disk"><target dev="vda" dpofua="on"></target></disk></devices></domain>`)
	if otherDevice != nil {
		t.Fatalf("other device: %+v", otherDevice)
	}
	for _, value := range []string{"on", "off", " ON ", "Off"} {
		if disksWithoutForceAccess(`<domain><devices><disk device="disk"><target dev="vda" dpofua="`+value+`"></target></disk></devices></domain>`) != nil {
			t.Fatalf("valid %q", value)
		}
	}
	mixed := disksWithoutForceAccess(`<domain><devices><disk device="disk"><target dev="vda" dpofua="on"></target></disk><disk device="cdrom"><target dev="sda" dpofua=""></target></disk><disk device="disk"><source file="/images/data.qcow2"></source><target dev="vdb" removable="on" dpofua=""></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "/images/data.qcow2" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if disksWithoutForceAccess("<not") != nil {
		t.Fatal("broken xml")
	}
	if disksWithoutForceAccess("  ") != nil {
		t.Fatal("blank definition")
	}
}

func TestVMDetailRendersMissingDiskForceAccess(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskForceAccess": []missingDiskForceAccess{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskforceaccess", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘强制访问", "dpofua", "不显示开关", "不改磁盘", "data-tip", "磁盘没有写明可移动", "vda", "/images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "removable=") {
		t.Fatal("notice showed the removable switch")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskforceaccess", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘已填写 dpofua") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 dpofua，没有数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
