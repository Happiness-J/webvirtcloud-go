package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutBootOrder(t *testing.T) {
	xmlText := `
	<domain><devices>
		<disk type="file" device="disk"><source file="/images/root.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vdb" bus="virtio"/><boot order="2"/></disk>
		<disk type="file" device="disk"><source file="/images/extra.qcow2"/><target dev="vdc" bus="sata"/><boot order=" 1 "/></disk>
		<disk type="file" device="disk"><source file="/images/blank.qcow2"/><target dev="vdd" bus="virtio"/><boot order=" "/></disk>
		<disk type="file" device="cdrom"><source file="/iso/install.iso"/><target dev="sda" bus="sata"/></disk>
		<disk type="block" device="DISK"><source dev="/dev/sdb"/><target dev="vde" bus="virtio"/><driver startupPolicy="optional"/></disk>
		<disk type="file" device="disk"><target dev="vdf" bus="virtio"/></disk>
		<disk type="file" device="disk"><source file="/images/notarget.qcow2"/></disk>
		<disk type="file"><source file="/images/nodevice.qcow2"/><target dev="vdg"/></disk>
	</devices></domain>`
	got := disksWithoutBootOrder(xmlText)
	want := []blankBootOrderDisk{
		{Target: "vda", Source: "/images/root.qcow2"},
		{Target: "vdd", Source: "/images/blank.qcow2"},
		{Target: "vde", Source: "/dev/sdb"},
		{Target: "vdf", Source: ""},
		{Target: "vdg", Source: "/images/nodevice.qcow2"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("item %d = %#v, want %#v", i, got[i], want[i])
		}
	}
	if disksWithoutBootOrder(`<domain><devices><disk device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><boot order="1"/></disk></devices></domain>`) != nil {
		t.Fatal("a disk with boot order was marked")
	}
	if disksWithoutBootOrder(`<domain><devices><disk device="cdrom"><source file="/iso/a.iso"/><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was marked")
	}
	if disksWithoutBootOrder(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("a guest without a disk was marked")
	}
	if disksWithoutBootOrder(`<domain></domain>`) != nil {
		t.Fatal("missing devices were marked")
	}
	if disksWithoutBootOrder("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if disksWithoutBootOrder("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersBlankDiskBootOrder(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankDiskBootOrder": []blankBootOrderDisk{{Target: "vda", Source: "/images/root.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankdiskbootorder", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明引导顺序", "vda", "/images/root.qcow2", "未写目标", "不改磁盘", "data-tip", "boot order", "启动策略"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankdiskbootorder", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已填写 boot order") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
