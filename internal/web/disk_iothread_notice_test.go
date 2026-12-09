package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutIOThread(t *testing.T) {
	if disksWithoutIOThread(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without disks was marked")
	}
	if disksWithoutIOThread(`<domain><devices><disk device="disk"><driver name="qemu"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("omitted iothread was marked")
	}
	blank := disksWithoutIOThread(`<domain><devices><disk device="disk"><driver name="qemu" iothread=""/><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vda" || blank[0].Source == "" {
		t.Fatalf("blank iothread: %+v", blank)
	}
	padded := disksWithoutIOThread(`<domain><devices><disk device="disk"><driver iothread="  "/><target dev="vdb"/></disk></devices></domain>`)
	if len(padded) != 1 || padded[0].Target != "vdb" {
		t.Fatalf("padded blank: %+v", padded)
	}
	zero := disksWithoutIOThread(`<domain><devices><disk device="disk"><driver iothread="0"/><target dev="vdc"/></disk></devices></domain>`)
	if len(zero) != 1 || zero[0].Target != "vdc" {
		t.Fatalf("zero: %+v", zero)
	}
	bad := disksWithoutIOThread(`<domain><devices><disk device="cdrom"><driver iothread="fast"/><target dev="sda"/></disk></devices></domain>`)
	if len(bad) != 1 || bad[0].Target != "sda" {
		t.Fatalf("non-integer: %+v", bad)
	}
	for _, value := range []string{"1", "2", " 8 "} {
		if disksWithoutIOThread(`<domain><devices><disk device="disk"><driver iothread="`+value+`"/><target dev="vda"/></disk></devices></domain>`) != nil {
			t.Fatalf("positive iothread %q was marked", value)
		}
	}
	mixed := disksWithoutIOThread(`<domain><devices><disk device="disk"><driver iothread="1"/><target dev="vda"/></disk><disk device="disk"><driver iothread="-1"/><target dev="vdb"/></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" {
		t.Fatalf("mixed: %+v", mixed)
	}
	if disksWithoutIOThread("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutIOThread("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskIOThread(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskIOThreads": []missingDiskIOThread{{Target: "vda", Source: "disk.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskiothread", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘 IO 线程", "iothread", "正整数", "不改磁盘", "data-tip", "没有写明磁盘驱动名称", "vda", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskiothread", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "IO 线程已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
