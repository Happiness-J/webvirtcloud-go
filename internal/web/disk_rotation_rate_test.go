package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutRotationRate(t *testing.T) {
	xmlText := `
	<domain><devices>
		<disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver queues="4"/><source file="/images/ok.qcow2"/><target dev="vdb" bus="virtio" rotation_rate="1"/></disk>
		<disk type="block" device="DISK"><source dev="/dev/sdc"/><target dev="vdc" bus="scsi" rotation_rate="  "/></disk>
		<disk type="file" device="disk"><driver io="native"/><source file="/images/fast.qcow2"/><target dev="vdd" bus="sata" rotation_rate="7200"/></disk>
		<disk type="file" device="disk"><source file="/images/zero.qcow2"/><target dev="vde" rotation_rate="0"/></disk>
		<disk type="file" device="disk"><target dev="vdf" rotation_rate=" 5400 "/></disk>
		<disk type="file" device="disk"><source file="/images/notarget.qcow2"/></disk>
		<disk type="file" device="cdrom"><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><target dev="sdb" rotation_rate=""/></disk>
	</devices></domain>`
	got := disksWithoutRotationRate(xmlText)
	want := []blankRotationRateDisk{
		{Target: "vda", Source: "/images/web.qcow2"},
		{Target: "vdc", Source: "/dev/sdc"},
		{Target: "", Source: "/images/notarget.qcow2"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("item %d = %#v, want %#v", i, got[i], want[i])
		}
	}
	if disksWithoutRotationRate(`<domain><devices><disk device="disk"><target dev="vda" rotation_rate="1"/></disk></devices></domain>`) != nil {
		t.Fatal("a filled rotation_rate was marked")
	}
	if disksWithoutRotationRate(`<domain><devices><disk device="cdrom"><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was marked")
	}
	if disksWithoutRotationRate(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("a guest without a disk was marked")
	}
	if disksWithoutRotationRate(`<domain></domain>`) != nil {
		t.Fatal("missing devices were marked")
	}
	if disksWithoutRotationRate("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if disksWithoutRotationRate("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersBlankRotationRate(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankRotationRateDisks": []blankRotationRateDisk{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankrotationrate", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明转速", "vda", "/images/web.qcow2", "未写目标", "不改磁盘", "data-tip", "rotation_rate", "默认转速", "队列深度", "异步模式"} {
		if !strings.Contains(body, want) {
			t.Fatalf("rendered notice missing %q:\n%s", want, body)
		}
	}
	empty := pageData{Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankrotationrate", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "转速已填写") {
		t.Fatalf("empty notice = %s", rendered.String())
	}
}
