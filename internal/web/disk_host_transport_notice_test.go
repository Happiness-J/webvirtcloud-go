package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutHostTransport(t *testing.T) {
	if disksWithoutHostTransport(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("empty devices")
	}
	if disksWithoutHostTransport(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2"><host name="nbd.example" transport="tcp"></host></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("tcp transport")
	}
	if disksWithoutHostTransport(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2"><host name="nbd.example"></host></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted transport")
	}
	if disksWithoutHostTransport(`<domain><devices><disk type="network" device="cdrom"><source protocol="nbd" name="images/boot.iso"><host name="nbd.example" transport=""></host></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	if disksWithoutHostTransport(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"><host transport=""></host></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("file source")
	}
	got := disksWithoutHostTransport(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2"><host name="nbd.example" transport=""></host></source><target dev="vda"></target></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "images/web.qcow2" {
		t.Fatalf("empty transport: %+v", got)
	}
	spaces := disksWithoutHostTransport(`<domain><devices><disk type="NETWORK" device="lun"><source protocol="rbd" name="pool/vol"><host name="rbd.example" transport="  "></host></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Target != "vdb" || spaces[0].Source != "pool/vol" {
		t.Fatalf("spaces: %+v", spaces)
	}
	for _, value := range []string{"rdma", "UNIX", " Tcp "} {
		known := disksWithoutHostTransport(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/ok.qcow2"><host name="nbd.example" transport="` + value + `"></host></source><target dev="vda"></target></disk></devices></domain>`)
		if known != nil {
			t.Fatalf("known transport %q: %+v", value, known)
		}
	}
	other := disksWithoutHostTransport(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/data.qcow2"><host name="nbd.example" transport="udp"></host></source><target dev="vdc"></target></disk></devices></domain>`)
	if len(other) != 1 || other[0].Target != "vdc" || other[0].Source != "images/data.qcow2" {
		t.Fatalf("unknown transport: %+v", other)
	}
	untyped := disksWithoutHostTransport(`<domain><devices><disk device="disk"><source protocol="nbd" name="images/data.qcow2"><host transport=""></host></source><target dev="vda"></target></disk></devices></domain>`)
	if untyped != nil {
		t.Fatal("omitted type is not a network disk")
	}
	port := disksWithoutHostTransport(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/ok.qcow2"><host name="nbd.example" port="" transport="tcp"></host></source><target dev="vda"></target></disk></devices></domain>`)
	if port != nil {
		t.Fatal("host port is not the transport")
	}
	nested := disksWithoutHostTransport(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/ok.qcow2"><host name="nbd.example" transport="tcp"><transport></transport></host></source><target dev="vda"></target></disk></devices></domain>`)
	if nested != nil {
		t.Fatal("nested transport")
	}
	outside := disksWithoutHostTransport(`<domain><disk type="network" device="disk"><source protocol="nbd" name="images/data.qcow2"><host transport=""></host></source><target dev="vda"></target></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatal("disk outside devices")
	}
	filesystem := disksWithoutHostTransport(`<domain><devices><filesystem><source><host transport=""></host></source></filesystem><disk type="network" device="disk"><source protocol="nbd" name="images/ok.qcow2"><host transport="tcp"></host></source><target dev="vda"></target></disk></devices></domain>`)
	if filesystem != nil {
		t.Fatal("filesystem transport")
	}
	backing := disksWithoutHostTransport(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/ok.qcow2"><host transport="unix"></host></source><backingStore><source protocol="nbd" name="images/base.qcow2"><host transport=""></host></source></backingStore><target dev="vda"></target></disk></devices></domain>`)
	if backing != nil {
		t.Fatal("backing transport")
	}
	hostname := disksWithoutHostTransport(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/ok.qcow2" tlsHostname=""><host name="" transport="rdma"></host></source><target dev="vda"></target></disk></devices></domain>`)
	if hostname != nil {
		t.Fatal("tls hostname is not the transport")
	}
	if disksWithoutHostTransport("<not") != nil {
		t.Fatal("broken xml")
	}
	if disksWithoutHostTransport("  ") != nil {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersMissingDiskHostTransport(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskHostTransports": []missingDiskHostTransport{{Target: "vda", Source: "images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskhosttransport", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘主机传输", "transport", "不显示传输方式", "不改磁盘", "data-tip", "没有写明磁盘主机端口", "vda", "images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, `transport="`) || strings.Contains(body, "nbd.example") || strings.Contains(body, ">tcp<") || strings.Contains(body, ">udp<") {
		t.Fatal("notice showed the transport")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskhosttransport", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网络数据盘已填写 host transport") {
		t.Fatal("empty state listed disks")
	}
	if !strings.Contains(rendered.String(), "没有填写 transport，没有网络数据盘，或这台虚拟机的定义读不到。") {
		t.Fatalf("empty hint: %s", rendered.String())
	}
}
