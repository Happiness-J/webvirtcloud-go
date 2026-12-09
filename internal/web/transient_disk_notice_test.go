package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTransientDisks(t *testing.T) {
	if transientDisks(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	marked := transientDisks(`<domain><devices><disk type="file" device="disk" transient="yes"><source file="/images/web.qcow2"></source><target dev="vda" bus="virtio"></target></disk></devices></domain>`)
	if len(marked) != 1 || marked[0].Target != "vda" || marked[0].Source != "/images/web.qcow2" {
		t.Fatal("transient data disk was not marked")
	}
	upper := transientDisks(`<domain><devices><disk device="lun" transient=" YES "><source dev="/dev/vdb"></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(upper) != 1 || upper[0].Target != "vdb" || upper[0].Source != "/dev/vdb" {
		t.Fatal("uppercase transient value was not marked")
	}
	named := transientDisks(`<domain><devices><disk device="floppy" transient="yes"><source name="pool/vol"></source><target dev="fda"></target></disk></devices></domain>`)
	if len(named) != 1 || named[0].Target != "fda" || named[0].Source != "pool/vol" {
		t.Fatal("transient floppy was not marked")
	}
	if transientDisks(`<domain><devices><disk device="disk"><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("disk without transient was marked")
	}
	if transientDisks(`<domain><devices><disk device="disk" transient="no"><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("transient no was marked")
	}
	if transientDisks(`<domain><devices><disk device="disk" transient="  "><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("blank transient was marked")
	}
	if transientDisks(`<domain><devices><disk device="cdrom" transient="yes"><target dev="sda" bus="sata"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	mixed := transientDisks(`<domain><devices><disk device="disk" transient="no"><target dev="vda"></target></disk><disk device="disk" transient="yes"><source file="/images/scratch.qcow2"></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "/images/scratch.qcow2" {
		t.Fatal("one transient disk among persistent disks was not marked")
	}
	if transientDisks("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if transientDisks("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersTransientDisk(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"TransientDisks": []transientDisk{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "transientdisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘仍是瞬时盘", "transient", "不改磁盘", "data-tip", "没有写明磁盘快照策略", "vda", "/images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "transientdisks", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘把 transient 写成了 yes") {
		t.Fatal("empty data rendered the transient notice")
	}
}
