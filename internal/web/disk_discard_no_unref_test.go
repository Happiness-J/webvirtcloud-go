package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutDiscardNoUnref(t *testing.T) {
	xmlText := `
	<domain><devices>
		<disk type="file" device="disk"><driver discard="unmap"/><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver discard_no_unref="on" detect_zeroes="unmap"/><source file="/images/ok.qcow2"/><target dev="vdb" bus="virtio"/></disk>
		<disk type="block" device="DISK"><driver discard_no_unref="off"/><source dev="/dev/sdc"/><target dev="vdc" bus="scsi"/></disk>
		<disk type="file" device="disk"><driver discard_no_unref=" ON " discard_granularity="4096"/><source file="/images/spaced.qcow2"/><target dev="vdd" bus="sata"/></disk>
		<disk type="file" device="disk"><driver discard_no_unref="  "/><source file="/images/blank.qcow2"/><target dev="vde"/></disk>
		<disk type="file" device="disk"><driver discard_no_unref="maybe"/><target dev="vdf"/></disk>
		<disk type="file" device="disk"><source file="/images/nodriver.qcow2"/></disk>
		<disk type="file" device="cdrom"><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><driver discard_no_unref="off"/><target dev="sdb"/></disk>
	</devices></domain>`
	got := disksWithoutDiscardNoUnref(xmlText)
	want := []discardNoUnrefDisk{
		{Target: "vda", Source: "/images/web.qcow2"},
		{Target: "vdc", Source: "/dev/sdc"},
		{Target: "vde", Source: "/images/blank.qcow2"},
		{Target: "vdf", Source: ""},
		{Target: "", Source: "/images/nodriver.qcow2"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("item %d = %#v, want %#v", i, got[i], want[i])
		}
	}
	if disksWithoutDiscardNoUnref(`<domain><devices><disk device="disk"><driver discard_no_unref="On"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("discard_no_unref on was marked")
	}
	if disksWithoutDiscardNoUnref(`<domain><devices><disk device="cdrom"><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was marked")
	}
	if disksWithoutDiscardNoUnref(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("a guest without a disk was marked")
	}
	if disksWithoutDiscardNoUnref(`<domain></domain>`) != nil {
		t.Fatal("missing devices were marked")
	}
	if disksWithoutDiscardNoUnref("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if disksWithoutDiscardNoUnref("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersDiscardNoUnref(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"DiscardNoUnrefDisks": []discardNoUnrefDisk{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "discardnounref", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘丢弃没有跳过无引用块", "vda", "/images/web.qcow2", "未写目标", "不改磁盘", "data-tip", "discard_no_unref", "无引用", "丢弃粒度", "零块检测"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "discardnounref", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
