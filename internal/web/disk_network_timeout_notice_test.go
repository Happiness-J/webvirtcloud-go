package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutNetworkTimeout(t *testing.T) {
	if disksWithoutNetworkTimeout(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("empty devices")
	}
	if disksWithoutNetworkTimeout(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/web.qcow2"><timeout seconds="30"></timeout></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("positive seconds")
	}
	if disksWithoutNetworkTimeout(`<domain><devices><disk type="network" device="disk"><source protocol="http" name="images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted timeout")
	}
	if disksWithoutNetworkTimeout(`<domain><devices><disk type="network" device="cdrom"><source protocol="https" name="images/boot.iso"><timeout seconds=""></timeout></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	if disksWithoutNetworkTimeout(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"><timeout seconds=""></timeout></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("file source")
	}
	got := disksWithoutNetworkTimeout(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/web.qcow2"><timeout seconds=""></timeout></source><target dev="vda"></target></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "images/web.qcow2" {
		t.Fatalf("empty seconds: %+v", got)
	}
	spaces := disksWithoutNetworkTimeout(`<domain><devices><disk type="NETWORK" device="lun"><source protocol="ftp" name="pool/vol"><timeout seconds="  "></timeout></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Target != "vdb" || spaces[0].Source != "pool/vol" {
		t.Fatalf("spaces: %+v", spaces)
	}
	missing := disksWithoutNetworkTimeout(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/data.qcow2"><timeout></timeout></source><target dev="vdc"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "vdc" || missing[0].Source != "images/data.qcow2" {
		t.Fatalf("missing seconds: %+v", missing)
	}
	zero := disksWithoutNetworkTimeout(`<domain><devices><disk type="network" device="disk"><source protocol="tftp" name="images/data.qcow2"><timeout seconds="0"></timeout></source><target dev="vdd"></target></disk></devices></domain>`)
	if len(zero) != 1 || zero[0].Target != "vdd" {
		t.Fatalf("zero: %+v", zero)
	}
	negative := disksWithoutNetworkTimeout(`<domain><devices><disk type="network" device="disk"><source protocol="ftps" name="images/data.qcow2"><timeout seconds="-1"></timeout></source></disk></devices></domain>`)
	if len(negative) != 1 || negative[0].Target != "" || negative[0].Source != "images/data.qcow2" {
		t.Fatalf("negative: %+v", negative)
	}
	fraction := disksWithoutNetworkTimeout(`<domain><devices><disk type="network" device="disk"><source protocol="sheepdog" name="images/data.qcow2"><timeout seconds="1.5"></timeout></source></disk></devices></domain>`)
	if len(fraction) != 1 {
		t.Fatalf("fraction: %+v", fraction)
	}
	leading := disksWithoutNetworkTimeout(`<domain><devices><disk type="network" device="disk"><source protocol="http" name="images/data.qcow2"><timeout seconds="01"></timeout></source><target dev="vde"></target></disk></devices></domain>`)
	if len(leading) != 1 || leading[0].Target != "vde" {
		t.Fatalf("leading zero: %+v", leading)
	}
	trimmed := disksWithoutNetworkTimeout(`<domain><devices><disk type=" network " device="disk"><source protocol="https" name="images/ok.qcow2"><timeout seconds=" 15 "></timeout></source><target dev="vda"></target></disk></devices></domain>`)
	if trimmed != nil {
		t.Fatalf("trimmed positive: %+v", trimmed)
	}
	untyped := disksWithoutNetworkTimeout(`<domain><devices><disk device="disk"><source protocol="https" name="images/data.qcow2"><timeout seconds=""></timeout></source><target dev="vda"></target></disk></devices></domain>`)
	if untyped != nil {
		t.Fatal("omitted type is not a network disk")
	}
	readahead := disksWithoutNetworkTimeout(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/ok.qcow2"><readahead size=""></readahead><timeout seconds="10"></timeout></source><target dev="vda"></target></disk></devices></domain>`)
	if readahead != nil {
		t.Fatal("network readahead is not the timeout")
	}
	nested := disksWithoutNetworkTimeout(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/ok.qcow2"><host><timeout seconds=""></timeout></host></source><target dev="vda"></target></disk></devices></domain>`)
	if nested != nil {
		t.Fatal("nested timeout")
	}
	outside := disksWithoutNetworkTimeout(`<domain><disk type="network" device="disk"><source protocol="https" name="images/data.qcow2"><timeout seconds=""></timeout></source><target dev="vda"></target></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatal("disk outside devices")
	}
	other := disksWithoutNetworkTimeout(`<domain><devices><filesystem><source><timeout seconds=""></timeout></source></filesystem><disk type="network" device="disk"><source protocol="https" name="images/ok.qcow2"><timeout seconds="20"></timeout></source><target dev="vda"></target></disk></devices></domain>`)
	if other != nil {
		t.Fatal("filesystem timeout")
	}
	backing := disksWithoutNetworkTimeout(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/ok.qcow2"><timeout seconds="20"></timeout></source><backingStore><source protocol="https" name="images/base.qcow2"><timeout seconds=""></timeout></source></backingStore><target dev="vda"></target></disk></devices></domain>`)
	if backing != nil {
		t.Fatal("backing timeout")
	}
	if disksWithoutNetworkTimeout("<not") != nil {
		t.Fatal("unreadable")
	}
	if disksWithoutNetworkTimeout("  ") != nil {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersMissingDiskNetworkTimeout(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskNetworkTimeouts": []missingDiskNetworkTimeout{{Target: "vda", Source: "images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisknetworktimeout", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘网络超时", "timeout", "不显示秒数", "不改磁盘", "data-tip", "没有写明磁盘网络预读", "vda", "images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "seconds=\"") || strings.Contains(body, "seconds=") {
		t.Fatal("notice showed timeout seconds")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisknetworktimeout", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网络数据盘已填写 timeout") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 timeout，没有网络数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
