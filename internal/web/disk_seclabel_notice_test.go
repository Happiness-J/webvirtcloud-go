package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutSecLabel(t *testing.T) {
	if disksWithoutSecLabel(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	missing := disksWithoutSecLabel(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"></source><target dev="vda"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "vda" || missing[0].Source != "/images/data.qcow2" {
		t.Fatal("data disk without a security label was not marked")
	}
	empty := disksWithoutSecLabel(`<domain><devices><disk device="lun"><source dev="/dev/sdb"></source><target dev="sdb"></target><seclabel></seclabel></disk></devices></domain>`)
	if len(empty) != 1 || empty[0].Target != "sdb" || empty[0].Source != "/dev/sdb" {
		t.Fatal("empty security label was not marked")
	}
	blank := disksWithoutSecLabel(`<domain><devices><disk device="disk"><source name="pool/data"></source><target dev="vdb"></target><seclabel model="  " relabel="  "><label>  </label></seclabel></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "pool/data" {
		t.Fatal("blank security label was not marked")
	}
	for _, xmlText := range []string{
		`<domain><devices><disk device="disk"><target dev="vda"></target><seclabel model="dac"></seclabel></disk></devices></domain>`,
		`<domain><devices><disk device="disk"><target dev="vda"></target><seclabel><label>system_u:object_r:svirt_image_t:s0</label></seclabel></disk></devices></domain>`,
		`<domain><devices><disk device="disk"><target dev="vda"></target><seclabel relabel="no"></seclabel></disk></devices></domain>`,
	} {
		if disksWithoutSecLabel(xmlText) != nil {
			t.Fatalf("filled security label was marked: %s", xmlText)
		}
	}
	if disksWithoutSecLabel(`<domain><devices><disk device="cdrom"><source file="/images/boot.iso"></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	if disksWithoutSecLabel(`<domain><devices><disk device="floppy"><source file="/images/boot.img"></source><target dev="fda"></target></disk></devices></domain>`) != nil {
		t.Fatal("floppy was marked")
	}
	mixed := disksWithoutSecLabel(`<domain><devices><disk device="disk"><source file="/images/a.qcow2"></source><target dev="vda"></target><seclabel model="dac"></seclabel></disk><disk device="disk"><source file="/images/b.qcow2"></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "/images/b.qcow2" {
		t.Fatal("one missing label among labeled disks was not marked")
	}
	if disksWithoutSecLabel("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutSecLabel("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskSecLabel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskSecLabel": []missingDiskSecLabel{{Target: "vda", Source: "/images/data.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskseclabel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明安全标签", "seclabel", "不改磁盘", "data-tip", "没有写明磁盘来源索引", "vda", "/images/data.qcow2", "未写目标", "光驱不参与"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskseclabel", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘没有填写 seclabel") {
		t.Fatal("empty data rendered the missing notice")
	}
}
