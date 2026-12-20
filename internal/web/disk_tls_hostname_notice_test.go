package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutTLSHostname(t *testing.T) {
	if disksWithoutTLSHostname(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("empty devices")
	}
	if disksWithoutTLSHostname(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2" tlsHostname="nbd.example"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("nonempty hostname")
	}
	if disksWithoutTLSHostname(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted hostname")
	}
	if disksWithoutTLSHostname(`<domain><devices><disk type="network" device="cdrom"><source protocol="nbd" name="images/boot.iso" tlsHostname=""></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	if disksWithoutTLSHostname(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2" tlsHostname=""></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("file source")
	}
	got := disksWithoutTLSHostname(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2" tlsHostname=""></source><target dev="vda"></target></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "images/web.qcow2" {
		t.Fatalf("empty hostname: %+v", got)
	}
	spaces := disksWithoutTLSHostname(`<domain><devices><disk type="NETWORK" device="lun"><source protocol="NBD" name="pool/vol" tlsHostname="  "></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Target != "vdb" || spaces[0].Source != "pool/vol" {
		t.Fatalf("spaces: %+v", spaces)
	}
	https := disksWithoutTLSHostname(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/data.qcow2" tlsHostname=""></source><target dev="vdc"></target></disk></devices></domain>`)
	if https != nil {
		t.Fatal("other protocol")
	}
	http := disksWithoutTLSHostname(`<domain><devices><disk type="network" device="disk"><source protocol="http" name="images/data.qcow2" tlsHostname=""></source><target dev="vdd"></target></disk></devices></domain>`)
	if http != nil {
		t.Fatal("http protocol")
	}
	trimmed := disksWithoutTLSHostname(`<domain><devices><disk type=" network " device="disk"><source protocol=" nbd " name="images/ok.qcow2" tlsHostname=" nbd.example "></source><target dev="vda"></target></disk></devices></domain>`)
	if trimmed != nil {
		t.Fatalf("trimmed nonempty: %+v", trimmed)
	}
	untyped := disksWithoutTLSHostname(`<domain><devices><disk device="disk"><source protocol="nbd" name="images/data.qcow2" tlsHostname=""></source><target dev="vda"></target></disk></devices></domain>`)
	if untyped != nil {
		t.Fatal("omitted type is not a network disk")
	}
	query := disksWithoutTLSHostname(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/ok.qcow2" tlsHostname="nbd.example" query=""></source><target dev="vda"></target></disk></devices></domain>`)
	if query != nil {
		t.Fatal("network query is not the hostname")
	}
	protocol := disksWithoutTLSHostname(`<domain><devices><disk type="network" device="disk"><source protocol="" name="images/data.qcow2" tlsHostname=""></source><target dev="vda"></target></disk></devices></domain>`)
	if protocol != nil {
		t.Fatal("blank protocol is not nbd")
	}
	nested := disksWithoutTLSHostname(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/ok.qcow2" tlsHostname="nbd.example"><host tlsHostname=""></host></source><target dev="vda"></target></disk></devices></domain>`)
	if nested != nil {
		t.Fatal("nested hostname")
	}
	outside := disksWithoutTLSHostname(`<domain><disk type="network" device="disk"><source protocol="nbd" name="images/data.qcow2" tlsHostname=""></source><target dev="vda"></target></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatal("disk outside devices")
	}
	other := disksWithoutTLSHostname(`<domain><devices><filesystem><source protocol="nbd" name="share" tlsHostname=""></source></filesystem><disk type="network" device="disk"><source protocol="nbd" name="images/ok.qcow2" tlsHostname="ok"></source><target dev="vda"></target></disk></devices></domain>`)
	if other != nil {
		t.Fatal("filesystem hostname")
	}
	backing := disksWithoutTLSHostname(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/ok.qcow2" tlsHostname="nbd.example"></source><backingStore><source protocol="nbd" name="images/base.qcow2" tlsHostname=""></source></backingStore><target dev="vda"></target></disk></devices></domain>`)
	if backing != nil {
		t.Fatal("backing hostname")
	}
	host := disksWithoutTLSHostname(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/ok.qcow2" tlsHostname="nbd.example"><host name=""></host></source><target dev="vda"></target></disk></devices></domain>`)
	if host != nil {
		t.Fatal("blank host is not the hostname")
	}
	if disksWithoutTLSHostname("<not") != nil {
		t.Fatal("unreadable")
	}
	if disksWithoutTLSHostname("  ") != nil {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersMissingDiskTLSHostname(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskTLSHostnames": []missingDiskTLSHostname{{Target: "vda", Source: "images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisktlshostname", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘 TLS 主机名", "tlsHostname", "不显示主机名", "不改磁盘", "data-tip", "没有写明磁盘主机", "vda", "images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "tlsHostname=\"") || strings.Contains(body, "tlsHostname=") || strings.Contains(body, "nbd.example") {
		t.Fatal("notice showed the hostname")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisktlshostname", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 nbd 网络数据盘已填写 tlsHostname") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 tlsHostname，没有 nbd 网络数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
