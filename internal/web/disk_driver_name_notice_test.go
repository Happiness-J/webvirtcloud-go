package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutDriverName(t *testing.T) {
	if disksWithoutDriverName(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without disks was marked")
	}
	if disksWithoutDriverName(`<domain><devices><disk type="file" device="cdrom"><driver io="native"/><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("optical drive was marked")
	}
	got := disksWithoutDriverName(`<domain><devices><disk type="file" device="disk"><driver io="native"/><source file="/var/lib/libvirt/images/a.qcow2"/><target dev="vda"/></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" {
		t.Fatalf("io without driver name: %+v", got)
	}
	blank := disksWithoutDriverName(`<domain><devices><disk type="file" device="disk"><driver name="  "/><target dev="vdb"/></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" {
		t.Fatalf("blank name: %+v", blank)
	}
	if disksWithoutDriverName(`<domain><devices><disk type="file" device="disk"><driver name="qemu" io="native"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("named driver was marked")
	}
	if disksWithoutDriverName("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutDriverName("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskDriverName(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskDriverNames": []missingDiskDriverName{{Target: "vda", Source: "/var/lib/libvirt/images/a.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskdrivername", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘驱动名称", "driver", "name", "不改磁盘", "data-tip", "磁盘没有写明异步模式", "vda"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskdrivername", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些磁盘没有填写") {
		t.Fatal("empty data rendered the missing notice")
	}
}
