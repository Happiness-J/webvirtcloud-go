package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestDefaultCacheDisksKeepsOnlyBlankCache(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><driver name="qemu" type="qcow2"/><source file="/images/web.qcow2"/><target dev="vda"/></disk>
		<disk type="file" device="disk"><driver cache="none"/><source file="/images/data.qcow2"/><target dev="vdb"/></disk>
		<disk type="file" device="disk"><driver cache=" "/><source file="/images/blank.qcow2"/><target dev="vdc"/></disk>
		<disk type="file" device="cdrom"><driver name="qemu"/><source file="/images/install.iso"/><target dev="sda"/></disk>
		<disk type="file" device="disk"><source file="/images/nodriver.qcow2"/><target dev="vdd"/></disk>
	</devices></domain>`
	got := defaultCacheDisks(xmlText)
	if len(got) != 3 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[1].Target != "vdc" || got[2].Target != "vdd" || got[2].Source != "/images/nodriver.qcow2" {
		t.Fatalf("disks = %#v", got)
	}
	if defaultCacheDisks(`<domain><devices><disk device="disk"><driver cache="writeback"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("explicit cache was marked")
	}
	if defaultCacheDisks("<not") != nil {
		t.Fatal("invalid XML produced disks")
	}
	if defaultCacheDisks("  ") != nil {
		t.Fatal("blank XML produced disks")
	}
}

func TestVMDetailRendersDefaultCache(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Host": store.Host{ID: "host", Name: "compute"}, "VM": "web",
		"Detail": libvirt.DomainDetail{Domain: libvirt.Domain{State: "running"}},
		"Boot":   bootInventory{}, "DefaultCache": []defaultCacheDisk{{Target: "vda", Source: "/images/web.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultcache", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"缓存仍是默认", "vda", "/images/web.qcow2", "不改缓存", "none"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultcache", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已写明缓存模式") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
