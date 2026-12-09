package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutAuthSecret(t *testing.T) {
	if disksWithoutAuthSecret(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without disks was marked")
	}
	if disksWithoutAuthSecret(`<domain><devices><disk type="network" device="disk"><source name="pool/vol"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("network disk without auth was marked")
	}
	if disksWithoutAuthSecret(`<domain><devices><disk type="file" device="disk"><auth username="libvirt"></auth><source file="/images/disk.qcow2"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("file disk was marked")
	}
	got := disksWithoutAuthSecret(`<domain><devices><disk type="network" device="disk"><source protocol="rbd" name="pool/vol"/><auth username="libvirt" type="ceph"></auth><target dev="vda" bus="virtio"/></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "pool/vol" {
		t.Fatalf("auth without secret: %+v", got)
	}
	blank := disksWithoutAuthSecret(`<domain><devices><disk type="network" device="disk"><source name="iqn.example"/><auth username="libvirt"><secret type="  " uuid="  "></secret></auth><target dev="vdb"/></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "iqn.example" {
		t.Fatalf("blank secret: %+v", blank)
	}
	if disksWithoutAuthSecret(`<domain><devices><disk type="network" device="cdrom"><source name="images/boot.iso"/><auth username="libvirt"></auth><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("optical network device was marked")
	}
	if disksWithoutAuthSecret(`<domain><devices><disk type="network" device="disk"><source name="pool/vol"/><auth username="libvirt"><secret type="ceph"></secret></auth><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("secret type was marked")
	}
	if disksWithoutAuthSecret(`<domain><devices><disk type="network" device="disk"><source name="pool/vol"/><auth username="libvirt"><secret uuid="11111111-2222-3333-4444-555555555555"></secret></auth><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("secret uuid was marked")
	}
	mixed := disksWithoutAuthSecret(`<domain><devices><disk type="network" device="disk"><source name="pool/a"/><auth username="libvirt"><secret type="ceph"></secret></auth><target dev="vda"/></disk><disk type="network" device="disk"><source name="pool/b"/><auth username="libvirt" type="ceph"></auth><target dev="vdb"/></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "pool/b" {
		t.Fatalf("one missing secret among named secrets: %+v", mixed)
	}
	if disksWithoutAuthSecret("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutAuthSecret("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskAuthSecret(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskAuthSecrets": []missingDiskAuthSecret{{Target: "vda", Source: "pool/vol"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskauthsecret", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘认证密钥", "secret", "不改磁盘", "data-tip", "没有写明磁盘认证", "vda", "pool/vol", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskauthsecret", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网络磁盘已有 auth") {
		t.Fatal("empty data rendered the missing notice")
	}
}
