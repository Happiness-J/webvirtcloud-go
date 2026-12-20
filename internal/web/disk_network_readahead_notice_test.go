package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutNetworkReadahead(t *testing.T) {
	if disksWithoutNetworkReadahead(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("empty devices")
	}
	if disksWithoutNetworkReadahead(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/web.qcow2"><readahead size="65536"></readahead></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("positive size")
	}
	if disksWithoutNetworkReadahead(`<domain><devices><disk type="network" device="disk"><source protocol="http" name="images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted readahead")
	}
	if disksWithoutNetworkReadahead(`<domain><devices><disk type="network" device="cdrom"><source protocol="https" name="images/boot.iso"><readahead size=""></readahead></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	if disksWithoutNetworkReadahead(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"><readahead size=""></readahead></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("file source")
	}
	got := disksWithoutNetworkReadahead(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/web.qcow2"><readahead size=""></readahead></source><target dev="vda"></target></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "images/web.qcow2" {
		t.Fatalf("blank size: %+v", got)
	}
	spaces := disksWithoutNetworkReadahead(`<domain><devices><disk type="NETWORK" device="lun"><source protocol="ftp" name="pool/vol"><readahead size="  "></readahead></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Target != "vdb" || spaces[0].Source != "pool/vol" {
		t.Fatalf("spaces: %+v", spaces)
	}
	missing := disksWithoutNetworkReadahead(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/data.qcow2"><readahead></readahead></source><target dev="vdc"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "vdc" {
		t.Fatalf("missing size: %+v", missing)
	}
	zero := disksWithoutNetworkReadahead(`<domain><devices><disk type="network" device="disk"><source protocol="tftp" name="images/data.qcow2"><readahead size="0"></readahead></source><target dev="vdd"></target></disk></devices></domain>`)
	if len(zero) != 1 || zero[0].Target != "vdd" {
		t.Fatalf("zero: %+v", zero)
	}
	negative := disksWithoutNetworkReadahead(`<domain><devices><disk type="network" device="disk"><source protocol="ftps" name="images/data.qcow2"><readahead size="-1"></readahead></source></disk></devices></domain>`)
	if len(negative) != 1 || negative[0].Target != "" || negative[0].Source != "images/data.qcow2" {
		t.Fatalf("negative: %+v", negative)
	}
	fraction := disksWithoutNetworkReadahead(`<domain><devices><disk type="network" device="disk"><source protocol="sheepdog" name="images/data.qcow2"><readahead size="1.5"></readahead></source></disk></devices></domain>`)
	if len(fraction) != 1 {
		t.Fatalf("fraction: %+v", fraction)
	}
	leading := disksWithoutNetworkReadahead(`<domain><devices><disk type="network" device="disk"><source protocol="http" name="images/data.qcow2"><readahead size="01"></readahead></source><target dev="vde"></target></disk></devices></domain>`)
	if len(leading) != 1 || leading[0].Target != "vde" {
		t.Fatalf("leading zero: %+v", leading)
	}
	trimmed := disksWithoutNetworkReadahead(`<domain><devices><disk type=" network " device="disk"><source protocol="https" name="images/ok.qcow2"><readahead size=" 4096 "></readahead></source><target dev="vda"></target></disk></devices></domain>`)
	if trimmed != nil {
		t.Fatalf("trimmed positive: %+v", trimmed)
	}
	untyped := disksWithoutNetworkReadahead(`<domain><devices><disk device="disk"><source protocol="https" name="images/data.qcow2"><readahead size=""></readahead></source><target dev="vda"></target></disk></devices></domain>`)
	if untyped != nil {
		t.Fatal("omitted type is not a network disk")
	}
	interval := disksWithoutNetworkReadahead(`<domain><devices><disk type="network" device="disk"><driver><statistics><statistic interval=""></statistic></statistics></driver><source protocol="https" name="images/ok.qcow2"><readahead size="1024"></readahead></source><target dev="vda"></target></disk></devices></domain>`)
	if interval != nil {
		t.Fatal("statistic interval is not the readahead")
	}
	nested := disksWithoutNetworkReadahead(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/ok.qcow2"><host><readahead size=""></readahead></host></source><target dev="vda"></target></disk></devices></domain>`)
	if nested != nil {
		t.Fatal("nested readahead")
	}
	outside := disksWithoutNetworkReadahead(`<domain><disk type="network" device="disk"><source protocol="https" name="images/data.qcow2"><readahead size=""></readahead></source><target dev="vda"></target></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatal("disk outside devices")
	}
	other := disksWithoutNetworkReadahead(`<domain><devices><filesystem><source><readahead size=""></readahead></source></filesystem><disk type="network" device="disk"><source protocol="https" name="images/ok.qcow2"><readahead size="2048"></readahead></source><target dev="vda"></target></disk></devices></domain>`)
	if other != nil {
		t.Fatal("filesystem readahead")
	}
	backing := disksWithoutNetworkReadahead(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/ok.qcow2"><readahead size="2048"></readahead></source><backingStore><source protocol="https" name="images/base.qcow2"><readahead size=""></readahead></source></backingStore><target dev="vda"></target></disk></devices></domain>`)
	if backing != nil {
		t.Fatal("backing readahead")
	}
	if disksWithoutNetworkReadahead("<not") != nil {
		t.Fatal("unreadable")
	}
	if disksWithoutNetworkReadahead("  ") != nil {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersMissingDiskNetworkReadahead(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskNetworkReadaheads": []missingDiskNetworkReadahead{{Target: "vda", Source: "images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisknetworkreadahead", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘网络预读", "readahead", "不显示预读大小", "不改磁盘", "data-tip", "没有写明磁盘统计间隔", "vda", "images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "size=\"") || strings.Contains(body, "size=") {
		t.Fatal("notice showed a readahead size")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisknetworkreadahead", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网络数据盘已填写 readahead") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 readahead，没有网络数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
