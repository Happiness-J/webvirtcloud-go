package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutHostPort(t *testing.T) {
	if disksWithoutHostPort(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without disks was marked")
	}
	if disksWithoutHostPort(`<domain><devices><disk type="network" device="disk"><source name="pool/vol"><host name="mon.example"></host></source><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("omitted port was marked")
	}
	got := disksWithoutHostPort(`<domain><devices><disk type="network" device="disk"><source protocol="rbd" name="pool/vol"><host name="mon.example" port=""></host></source><target dev="vda" bus="virtio"/></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "pool/vol" {
		t.Fatalf("empty port: %+v", got)
	}
	blank := disksWithoutHostPort(`<domain><devices><disk type="network" device="disk"><source name="iqn.example"><host name="target.example" port="  "></host></source><target dev="vdb"/></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "iqn.example" {
		t.Fatalf("blank port: %+v", blank)
	}
	bad := disksWithoutHostPort(`<domain><devices><disk type="network" device="disk"><source name="pool/vol"><host name="mon.example" port="abc"></host></source><target dev="vdc"/></disk></devices></domain>`)
	if len(bad) != 1 || bad[0].Target != "vdc" {
		t.Fatalf("non-numeric port: %+v", bad)
	}
	if disksWithoutHostPort(`<domain><devices><disk type="network" device="disk"><source name="pool/vol"><host name="mon.example" port="6789"></host></source><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("numeric port was marked")
	}
	if disksWithoutHostPort(`<domain><devices><disk type="network" device="disk"><source name="pool/vol"><host name="mon.example" port=" 3260 "></host></source><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("padded numeric port was marked")
	}
	if disksWithoutHostPort(`<domain><devices><disk type="file" device="disk"><source file="/images/disk.qcow2"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("file disk was marked")
	}
	if disksWithoutHostPort(`<domain><devices><disk type="network" device="cdrom"><source name="images/boot.iso"><host name="mon.example" port=""></host></source><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("optical network device was marked")
	}
	if disksWithoutHostPort(`<domain><devices><disk type="network" device="disk"><source name="pool/vol"><host name="  " port=""></host></source><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("host without a name was marked")
	}
	if disksWithoutHostPort(`<domain><devices><disk type="network" device="disk"><source name="pool/vol"><host name="mon.example"></host><host name="mon.other" port="6789"></host></source><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("omitted port beside a numeric port was marked")
	}
	mixed := disksWithoutHostPort(`<domain><devices><disk type="network" device="disk"><source name="pool/a"><host name="mon.example" port="6789"></host></source><target dev="vda"/></disk><disk type="network" device="disk"><source name="pool/b"><host name="mon.other" port="no"></host></source><target dev="vdb"/></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdb" || mixed[0].Source != "pool/b" {
		t.Fatalf("one invalid port among numeric ports: %+v", mixed)
	}
	if disksWithoutHostPort("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if disksWithoutHostPort("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingDiskHostPort(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskHostPorts": []missingDiskHostPort{{Target: "vda", Source: "pool/vol"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskhostport", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘主机端口", "port", "不改磁盘", "data-tip", "没有写明磁盘主机", "vda", "pool/vol", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskhostport", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网络磁盘已有 host name") {
		t.Fatal("empty data rendered the missing notice")
	}
}
