package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutFormat(t *testing.T) {
	if disksWithoutFormat(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	got := disksWithoutFormat(`<domain><devices><disk device="disk"><driver name="qemu"/><source file="/images/web.qcow2"/><target dev="vda"/></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" {
		t.Fatalf("disk without a format: %+v", got)
	}
	blank := disksWithoutFormat(`<domain><devices><disk device="disk"><driver type="  "/><source dev="/dev/sdb"/><target dev="vdb"/></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "/dev/sdb" {
		t.Fatalf("blank format: %+v", blank)
	}
	unknown := disksWithoutFormat(`<domain><devices><disk device="disk"><driver type="other"/><target dev="vdc"/></disk></devices></domain>`)
	if len(unknown) != 1 || unknown[0].Target != "vdc" {
		t.Fatalf("unknown format: %+v", unknown)
	}
	for _, format := range []string{"raw", "qcow2", "qcow", "vmdk", "luks", "aio"} {
		if disksWithoutFormat(`<domain><devices><disk device="disk"><driver name="qemu" type="`+format+`"/><target dev="vda"/></disk></devices></domain>`) != nil {
			t.Fatalf("%s was marked", format)
		}
	}
	if disksWithoutFormat(`<domain><devices><disk device="cdrom"><driver name="qemu"/><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("optical drive was marked")
	}
	mixed := disksWithoutFormat(`<domain><devices><disk device="disk"><driver name="qemu" type="qcow2"/><target dev="vda"/></disk><disk device="disk"><driver name="qemu"/><target dev="vdb"/></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" {
		t.Fatalf("one unset format among known formats: %+v", mixed)
	}
	if disksWithoutFormat("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutFormat("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskFormat(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskFormats": []missingDiskFormat{{Target: "vda", Source: "/images/web.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskformat", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘格式", "driver type", "qcow2", "vda", "/images/web.qcow2", "不改磁盘", "data-tip", "没有写明磁盘驱动名称"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskformat", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘没有填写 driver type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
