package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutAuth(t *testing.T) {
	if disksWithoutAuth(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without disks was marked")
	}
	if disksWithoutAuth(`<domain><devices><disk type="file" device="disk"><source file="/images/disk.qcow2"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("file disk was marked")
	}
	got := disksWithoutAuth(`<domain><devices><disk type="network" device="disk"><source protocol="rbd" name="pool/vol"/><target dev="vda" bus="virtio"/></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "pool/vol" {
		t.Fatalf("network disk without auth: %+v", got)
	}
	blank := disksWithoutAuth(`<domain><devices><disk type="network" device="disk"><source protocol="iscsi" name="iqn.example"/><auth username="  "/><target dev="vdb"/></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "iqn.example" {
		t.Fatalf("blank username: %+v", blank)
	}
	if disksWithoutAuth(`<domain><devices><disk type="network" device="cdrom"><source protocol="http" name="images/boot.iso"/><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("optical network device was marked")
	}
	if disksWithoutAuth(`<domain><devices><disk type="block" device="disk"><source dev="/dev/sdb"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("block disk was marked")
	}
	if disksWithoutAuth(`<domain><devices><disk type="network" device="disk"><source protocol="rbd" name="pool/vol"/><auth username="libvirt"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("named username was marked")
	}
	mixed := disksWithoutAuth(`<domain><devices><disk type="network" device="disk"><source name="pool/a"/><auth username="libvirt"/><target dev="vda"/></disk><disk type="network" device="disk"><source name="pool/b"/><target dev="vdb"/></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "pool/b" {
		t.Fatalf("one missing auth among named users: %+v", mixed)
	}
	if disksWithoutAuth("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutAuth("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskAuth(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskAuth": []missingDiskAuth{{Target: "vda", Source: "pool/vol"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskauth", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘认证", "username", "不改磁盘", "data-tip", "没有写明网络磁盘协议", "vda", "pool/vol", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskauth", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网络磁盘没有填写 auth username") {
		t.Fatal("empty data rendered the missing notice")
	}
}
