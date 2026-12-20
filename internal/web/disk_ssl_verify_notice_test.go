package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutSSLVerify(t *testing.T) {
	if disksWithoutSSLVerify(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("empty devices")
	}
	if disksWithoutSSLVerify(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/web.qcow2"><ssl verify="yes"></ssl></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("yes verify")
	}
	if disksWithoutSSLVerify(`<domain><devices><disk type="network" device="disk"><source protocol="ftps" name="images/web.qcow2"><ssl verify="no"></ssl></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("no verify")
	}
	if disksWithoutSSLVerify(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted ssl")
	}
	if disksWithoutSSLVerify(`<domain><devices><disk type="network" device="cdrom"><source protocol="https" name="images/boot.iso"><ssl verify=""></ssl></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	if disksWithoutSSLVerify(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"><ssl verify=""></ssl></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("file source")
	}
	got := disksWithoutSSLVerify(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/web.qcow2"><ssl verify=""></ssl></source><target dev="vda"></target></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "images/web.qcow2" {
		t.Fatalf("empty verify: %+v", got)
	}
	spaces := disksWithoutSSLVerify(`<domain><devices><disk type="NETWORK" device="lun"><source protocol="FTPS" name="pool/vol"><ssl verify="  "></ssl></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Target != "vdb" || spaces[0].Source != "pool/vol" {
		t.Fatalf("spaces: %+v", spaces)
	}
	http := disksWithoutSSLVerify(`<domain><devices><disk type="network" device="disk"><source protocol="http" name="images/data.qcow2"><ssl verify="yes"></ssl></source><target dev="vdc"></target></disk></devices></domain>`)
	if http != nil {
		t.Fatal("http protocol")
	}
	nbd := disksWithoutSSLVerify(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/data.qcow2"><ssl verify=""></ssl></source><target dev="vdd"></target></disk></devices></domain>`)
	if nbd != nil {
		t.Fatal("nbd protocol")
	}
	trimmed := disksWithoutSSLVerify(`<domain><devices><disk type=" network " device="disk"><source protocol=" https " name="images/ok.qcow2"><ssl verify=" YES "></ssl></source><target dev="vda"></target></disk></devices></domain>`)
	if trimmed != nil {
		t.Fatalf("trimmed yes: %+v", trimmed)
	}
	untyped := disksWithoutSSLVerify(`<domain><devices><disk device="disk"><source protocol="https" name="images/data.qcow2"><ssl verify=""></ssl></source><target dev="vda"></target></disk></devices></domain>`)
	if untyped != nil {
		t.Fatal("omitted type is not a network disk")
	}
	missing := disksWithoutSSLVerify(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/web.qcow2"><ssl></ssl></source><target dev="vda"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "vda" {
		t.Fatalf("omitted verify attribute: %+v", missing)
	}
	other := disksWithoutSSLVerify(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/web.qcow2"><ssl verify="maybe"></ssl></source><target dev="vda"></target></disk></devices></domain>`)
	if len(other) != 1 {
		t.Fatal("unknown verify")
	}
	transport := disksWithoutSSLVerify(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/ok.qcow2"><host transport="tcp" name="store.example"></host></source><target dev="vda"></target></disk></devices></domain>`)
	if transport != nil {
		t.Fatal("host transport is not ssl verify")
	}
	protocol := disksWithoutSSLVerify(`<domain><devices><disk type="network" device="disk"><source protocol="" name="images/data.qcow2"><ssl verify=""></ssl></source><target dev="vda"></target></disk></devices></domain>`)
	if protocol != nil {
		t.Fatal("blank protocol is not https or ftps")
	}
	nested := disksWithoutSSLVerify(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/ok.qcow2"><ssl verify="yes"><ssl verify=""></ssl></ssl></source><target dev="vda"></target></disk></devices></domain>`)
	if nested != nil {
		t.Fatal("nested ssl")
	}
	outside := disksWithoutSSLVerify(`<domain><disk type="network" device="disk"><source protocol="https" name="images/data.qcow2"><ssl verify=""></ssl></source><target dev="vda"></target></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatal("disk outside devices")
	}
	filesystem := disksWithoutSSLVerify(`<domain><devices><filesystem><source protocol="https" name="share"><ssl verify=""></ssl></source></filesystem><disk type="network" device="disk"><source protocol="https" name="images/ok.qcow2"><ssl verify="no"></ssl></source><target dev="vda"></target></disk></devices></domain>`)
	if filesystem != nil {
		t.Fatal("filesystem ssl")
	}
	backing := disksWithoutSSLVerify(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/ok.qcow2"><ssl verify="yes"></ssl></source><backingStore><source protocol="https" name="images/base.qcow2"><ssl verify=""></ssl></source></backingStore><target dev="vda"></target></disk></devices></domain>`)
	if backing != nil {
		t.Fatal("backing ssl")
	}
	if disksWithoutSSLVerify("<not") != nil {
		t.Fatal("unreadable")
	}
	if disksWithoutSSLVerify("  ") != nil {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersMissingDiskSSLVerify(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskSSLVerifies": []missingDiskSSLVerify{{Target: "vda", Source: "images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisksslverify", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘 SSL 校验", "verify", "不显示校验", "不改磁盘", "data-tip", "没有写明磁盘主机传输", "vda", "images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "verify=\"") || strings.Contains(body, "verify=") {
		t.Fatal("notice showed the verify value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisksslverify", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 https 或 ftps 网络数据盘已填写 ssl") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 ssl，没有 https 或 ftps 网络数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
