package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutAddress(t *testing.T) {
	if disksWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	missing := disksWithoutAddress(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"></source><target dev="vda" bus="virtio"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "vda" || missing[0].Source != "/images/data.qcow2" {
		t.Fatal("data disk without an address was not marked")
	}
	blank := disksWithoutAddress(`<domain><devices><disk device="lun"><source dev="/dev/sdb"></source><target dev="sdb" bus="scsi"></target><address type="  "></address></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "sdb" || blank[0].Source != "/dev/sdb" {
		t.Fatal("blank address type was not marked")
	}
	if disksWithoutAddress(`<domain><devices><disk device="disk"><source file="/images/data.qcow2"></source><target dev="vda" bus="virtio"></target><address type="pci"></address></disk></devices></domain>`) != nil {
		t.Fatal("addressed disk was marked")
	}
	if disksWithoutAddress(`<domain><devices><disk device="cdrom"><source file="/images/boot.iso"></source><target dev="sda" bus="sata"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	if disksWithoutAddress(`<domain><devices><disk device="floppy"><source file="/images/boot.img"></source><target dev="fda"></target></disk></devices></domain>`) != nil {
		t.Fatal("floppy was marked")
	}
	mixed := disksWithoutAddress(`<domain><devices><disk device="disk"><target dev="vda" bus="virtio"></target><address type="pci"></address></disk><disk device="disk"><source name="pool/data"></source><target dev="vdb" bus="virtio"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "pool/data" {
		t.Fatal("one missing address among addressed disks was not marked")
	}
	if disksWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskAddresses": []missingDiskAddress{{Target: "vda", Source: "/images/data.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘地址", "address", "不改磁盘", "data-tip", "没有写明磁盘目标", "vda", "/images/data.qcow2", "未写目标", "光驱不参与"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskaddress", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘没有填写 address") {
		t.Fatal("empty data rendered the missing notice")
	}
}
