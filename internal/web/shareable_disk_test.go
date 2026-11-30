package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestShareableDisksSkipPrivateAndOptical(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><source file="/images/root.qcow2"/><target dev="vda"/></disk>
		<disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vdb"/><shareable/></disk>
		<disk type="block" device="disk"><source dev="/dev/sdb"/><target dev="vdc"/><shareable/></disk>
		<disk type="network" device="disk"><source protocol="rbd" name="pool/shared"/><target dev="vdd"/><shareable/></disk>
		<disk type="file" device="cdrom"><source file="/images/install.iso"/><target dev="sda"/><shareable/></disk>
		<disk type="file" device="disk"><source file="/images/blank.qcow2"/><target dev=""/><shareable/></disk>
	</devices></domain>`
	got := shareableDisks(xmlText)
	if len(got) != 3 || got[0].Target != "vdb" || got[0].Source != "/images/data.qcow2" || got[1].Target != "vdc" || got[1].Source != "/dev/sdb" || got[2].Target != "vdd" || got[2].Source != "pool/shared" {
		t.Fatalf("shareable = %+v", got)
	}
	if shareableDisks(`<domain><devices><disk device="disk"><source file="/images/root.qcow2"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("a private disk was listed")
	}
	if shareableDisks("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if shareableDisks("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersShareableDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"ShareableDisks": []shareableDisk{{Target: "vdb", Source: "/images/data.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "shareabledisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"数据盘仍可共享", "vdb", "/images/data.qcow2", "不改磁盘", "同时写"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "shareabledisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有带共享标记的数据盘") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
