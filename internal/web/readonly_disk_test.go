package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestReadonlyDisksSkipWritableAndOptical(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><source file="/images/root.qcow2"/><target dev="vda"/></disk>
		<disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vdb"/><readonly/></disk>
		<disk type="block" device="disk"><source dev="/dev/sdb"/><target dev="vdc"/><readonly/></disk>
		<disk type="network" device="disk"><source protocol="rbd" name="pool/ro"/><target dev="vdd"/><readonly/></disk>
		<disk type="file" device="cdrom"><source file="/images/install.iso"/><target dev="sda"/><readonly/></disk>
		<disk type="file" device="disk"><source file="/images/blank.qcow2"/><target dev=""/><readonly/></disk>
	</devices></domain>`
	got := readonlyDisks(xmlText)
	if len(got) != 3 || got[0].Target != "vdb" || got[0].Source != "/images/data.qcow2" || got[1].Target != "vdc" || got[1].Source != "/dev/sdb" || got[2].Target != "vdd" || got[2].Source != "pool/ro" {
		t.Fatalf("readonly = %+v", got)
	}
	if readonlyDisks(`<domain><devices><disk device="disk"><source file="/images/root.qcow2"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("a writable disk was listed")
	}
	if readonlyDisks("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if readonlyDisks("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersReadonlyDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"ReadonlyDisks": []readonlyDisk{{Target: "vdb", Source: "/images/data.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "readonlydisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"数据盘仍是只读", "vdb", "/images/data.qcow2", "不改磁盘", "写入会被拒绝"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "readonlydisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "没有带只读标记的数据盘") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
