package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutFileDescriptorGroup(t *testing.T) {
	if disksWithoutFileDescriptorGroup(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no disk")
	}
	if disksWithoutFileDescriptorGroup(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2" fdgroup="images"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("named group")
	}
	if disksWithoutFileDescriptorGroup(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted attribute")
	}
	if disksWithoutFileDescriptorGroup(`<domain><devices><disk type="file" device="cdrom"><source file="/images/boot.iso" fdgroup=""></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical")
	}
	if disksWithoutFileDescriptorGroup(`<domain><devices><disk type="block" device="disk"><source dev="/dev/vdb" fdgroup=""></source><target dev="vdb"></target></disk></devices></domain>`) != nil {
		t.Fatal("block source")
	}
	if disksWithoutFileDescriptorGroup(`<domain><devices><disk type="network" device="disk"><source name="pool/vol" fdgroup=""></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("network source")
	}
	if disksWithoutFileDescriptorGroup(`<domain><devices><disk device="disk"><source file="/images/web.qcow2" fdgroup=""></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("untyped source")
	}
	got := disksWithoutFileDescriptorGroup(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2" fdgroup=""></source><target dev="vda"></target></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" {
		t.Fatalf("empty: %+v", got)
	}
	blank := disksWithoutFileDescriptorGroup(`<domain><devices><disk type="FILE" device="lun"><source file="/images/data.qcow2" fdgroup="  "></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "/images/data.qcow2" {
		t.Fatalf("blank: %+v", blank)
	}
	spaced := disksWithoutFileDescriptorGroup(`<domain><devices><disk type=" file " device="floppy"><source file="/images/floppy.img" fdgroup=" group "></source><target dev="fda"></target></disk></devices></domain>`)
	if spaced != nil {
		t.Fatalf("spaced name: %+v", spaced)
	}
	untypedDevice := disksWithoutFileDescriptorGroup(`<domain><devices><disk type="file"><source file="/images/data.qcow2" fdgroup=""></source><target dev="vdc"></target></disk></devices></domain>`)
	if len(untypedDevice) != 1 || untypedDevice[0].Target != "vdc" {
		t.Fatalf("untyped device: %+v", untypedDevice)
	}
	nested := disksWithoutFileDescriptorGroup(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"><auth fdgroup=""></auth></source><target dev="vda"></target></disk></devices></domain>`)
	if nested != nil {
		t.Fatalf("nested: %+v", nested)
	}
	outside := disksWithoutFileDescriptorGroup(`<domain><disk type="file" device="disk"><source file="/images/data.qcow2" fdgroup=""></source><target dev="vda"></target></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatalf("outside devices: %+v", outside)
	}
	otherDevice := disksWithoutFileDescriptorGroup(`<domain><devices><controller type="scsi"><source fdgroup=""></source></controller><disk type="file" device="disk"><source file="/images/ok.qcow2" fdgroup="images"></source><target dev="vda"></target></disk></devices></domain>`)
	if otherDevice != nil {
		t.Fatalf("other device: %+v", otherDevice)
	}
	slices := disksWithoutFileDescriptorGroup(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2" fdgroup="images"><slices><slice type="storage" offset="" size=""></slice></slices></source><target dev="vda"></target></disk></devices></domain>`)
	if slices != nil {
		t.Fatalf("storage slice does not fill group: %+v", slices)
	}
	mixed := disksWithoutFileDescriptorGroup(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2" fdgroup="images" index="1"><slices><slice type="storage" offset="0" size="512"></slice></slices></source><target dev="vda"></target></disk><disk type="file" device="cdrom"><source file="/images/boot.iso" fdgroup=""></source><target dev="sda"></target></disk><disk type="file" device="disk"><source file="/images/data.qcow2" fdgroup=""></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "/images/data.qcow2" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if disksWithoutFileDescriptorGroup("<not") != nil {
		t.Fatal("broken xml")
	}
	if disksWithoutFileDescriptorGroup("  ") != nil {
		t.Fatal("blank definition")
	}
}

func TestVMDetailRendersMissingDiskFileDescriptorGroup(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskFileDescriptorGroups": []missingDiskFileDescriptorGroup{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskfiledescriptorgroup", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘文件描述符组", "fdgroup", "不显示组名", "不改磁盘", "data-tip", "没有写明磁盘存储切片", "vda", "/images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "fdgroup=") {
		t.Fatal("notice showed a group value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskfiledescriptorgroup", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些文件来源的数据盘已填写 source fdgroup") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 fdgroup，没有文件来源的数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
