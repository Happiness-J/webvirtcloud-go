package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDiscardOffDisksSkipsUnmap(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><driver discard="ignore"/><source file="/images/root.qcow2"/><target dev="vda"/></disk>
		<disk type="file" device="disk"><driver discard="unmap"/><source file="/images/data.qcow2"/><target dev="vdb"/></disk>
		<disk type="block" device="disk"><source dev="/dev/sdb"/><target dev="vdc"/></disk>
		<disk type="file" device="cdrom"><driver discard="unmap"/><source file="/images/install.iso"/><target dev="sda"/></disk>
	</devices></domain>`
	got := discardOffDisks(xmlText)
	if len(got) != 2 || got[0].Target != "vda" || got[0].Source != "/images/root.qcow2" || got[1].Target != "vdc" || got[1].Source != "/dev/sdb" {
		t.Fatalf("discard off = %#v", got)
	}
	if discardOffDisks("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
}

func TestVMDetailRendersDiscardOffDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"DiscardOff": []discardOffDisk{{Target: "vda", Source: "/images/root.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "discardoff", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有开启空间回收", "vda", "/images/root.qcow2", "不改配置"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "discardoff", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已开启空间回收") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
