package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutNetworkQuery(t *testing.T) {
	if disksWithoutNetworkQuery(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("empty devices")
	}
	if disksWithoutNetworkQuery(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/web.qcow2" query="rev=1"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("nonempty query")
	}
	if disksWithoutNetworkQuery(`<domain><devices><disk type="network" device="disk"><source protocol="http" name="images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted query")
	}
	if disksWithoutNetworkQuery(`<domain><devices><disk type="network" device="cdrom"><source protocol="https" name="images/boot.iso" query=""></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	if disksWithoutNetworkQuery(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2" query=""></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("file source")
	}
	got := disksWithoutNetworkQuery(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/web.qcow2" query=""></source><target dev="vda"></target></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "images/web.qcow2" {
		t.Fatalf("empty query: %+v", got)
	}
	spaces := disksWithoutNetworkQuery(`<domain><devices><disk type="NETWORK" device="lun"><source protocol="HTTP" name="pool/vol" query="  "></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Target != "vdb" || spaces[0].Source != "pool/vol" {
		t.Fatalf("spaces: %+v", spaces)
	}
	ftp := disksWithoutNetworkQuery(`<domain><devices><disk type="network" device="disk"><source protocol="ftp" name="images/data.qcow2" query=""></source><target dev="vdc"></target></disk></devices></domain>`)
	if ftp != nil {
		t.Fatal("other protocol")
	}
	nbd := disksWithoutNetworkQuery(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/data.qcow2" query=""></source><target dev="vdd"></target></disk></devices></domain>`)
	if nbd != nil {
		t.Fatal("nbd protocol")
	}
	trimmed := disksWithoutNetworkQuery(`<domain><devices><disk type=" network " device="disk"><source protocol=" https " name="images/ok.qcow2" query=" rev=2 "></source><target dev="vda"></target></disk></devices></domain>`)
	if trimmed != nil {
		t.Fatalf("trimmed nonempty: %+v", trimmed)
	}
	untyped := disksWithoutNetworkQuery(`<domain><devices><disk device="disk"><source protocol="https" name="images/data.qcow2" query=""></source><target dev="vda"></target></disk></devices></domain>`)
	if untyped != nil {
		t.Fatal("omitted type is not a network disk")
	}
	timeout := disksWithoutNetworkQuery(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/ok.qcow2" query="rev=1"><timeout seconds=""></timeout></source><target dev="vda"></target></disk></devices></domain>`)
	if timeout != nil {
		t.Fatal("network timeout is not the query")
	}
	protocol := disksWithoutNetworkQuery(`<domain><devices><disk type="network" device="disk"><source protocol="" name="images/data.qcow2" query=""></source><target dev="vda"></target></disk></devices></domain>`)
	if protocol != nil {
		t.Fatal("blank protocol is not http or https")
	}
	nested := disksWithoutNetworkQuery(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/ok.qcow2" query="rev=1"><host query=""></host></source><target dev="vda"></target></disk></devices></domain>`)
	if nested != nil {
		t.Fatal("nested query")
	}
	outside := disksWithoutNetworkQuery(`<domain><disk type="network" device="disk"><source protocol="https" name="images/data.qcow2" query=""></source><target dev="vda"></target></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatal("disk outside devices")
	}
	other := disksWithoutNetworkQuery(`<domain><devices><filesystem><source protocol="https" name="share" query=""></source></filesystem><disk type="network" device="disk"><source protocol="http" name="images/ok.qcow2" query="ok"></source><target dev="vda"></target></disk></devices></domain>`)
	if other != nil {
		t.Fatal("filesystem query")
	}
	backing := disksWithoutNetworkQuery(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/ok.qcow2" query="rev=1"></source><backingStore><source protocol="https" name="images/base.qcow2" query=""></source></backingStore><target dev="vda"></target></disk></devices></domain>`)
	if backing != nil {
		t.Fatal("backing query")
	}
	if disksWithoutNetworkQuery("<not") != nil {
		t.Fatal("unreadable")
	}
	if disksWithoutNetworkQuery("  ") != nil {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersMissingDiskNetworkQuery(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskNetworkQueries": []missingDiskNetworkQuery{{Target: "vda", Source: "images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisknetworkquery", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘网络查询", "query", "不显示查询串", "不改磁盘", "data-tip", "没有写明网络磁盘协议", "vda", "images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "query=\"") || strings.Contains(body, "query=") || strings.Contains(body, "rev=") {
		t.Fatal("notice showed the query")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisknetworkquery", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 http 或 https 网络数据盘已填写 query") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 query，没有 http 或 https 网络数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
