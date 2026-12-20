package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutNetworkCookie(t *testing.T) {
	if disksWithoutNetworkCookie(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("empty devices")
	}
	if disksWithoutNetworkCookie(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/web.qcow2"><cookie name="session">token</cookie></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("cookie name")
	}
	if disksWithoutNetworkCookie(`<domain><devices><disk type="network" device="disk"><source protocol="http" name="images/web.qcow2"><cookie name="a.b_c-1">ok</cookie></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("punctuation cookie name")
	}
	if disksWithoutNetworkCookie(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted cookie")
	}
	if disksWithoutNetworkCookie(`<domain><devices><disk type="network" device="cdrom"><source protocol="https" name="images/boot.iso"><cookie name=""></cookie></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	if disksWithoutNetworkCookie(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"><cookie name=""></cookie></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("file source")
	}
	got := disksWithoutNetworkCookie(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/web.qcow2"><cookie name=""></cookie></source><target dev="vda"></target></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "images/web.qcow2" {
		t.Fatalf("empty name: %+v", got)
	}
	spaces := disksWithoutNetworkCookie(`<domain><devices><disk type="NETWORK" device="lun"><source protocol="HTTP" name="pool/vol"><cookie name="  "></cookie></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Target != "vdb" || spaces[0].Source != "pool/vol" {
		t.Fatalf("spaces: %+v", spaces)
	}
	ftp := disksWithoutNetworkCookie(`<domain><devices><disk type="network" device="disk"><source protocol="ftp" name="images/data.qcow2"><cookie name=""></cookie></source><target dev="vdc"></target></disk></devices></domain>`)
	if ftp != nil {
		t.Fatal("other protocol")
	}
	nbd := disksWithoutNetworkCookie(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/data.qcow2"><cookie name="session"></cookie></source><target dev="vdd"></target></disk></devices></domain>`)
	if nbd != nil {
		t.Fatal("nbd protocol")
	}
	trimmed := disksWithoutNetworkCookie(`<domain><devices><disk type=" network " device="disk"><source protocol=" https " name="images/ok.qcow2"><cookie name="Session"></cookie></source><target dev="vda"></target></disk></devices></domain>`)
	if trimmed != nil {
		t.Fatalf("trimmed protocol name: %+v", trimmed)
	}
	padded := disksWithoutNetworkCookie(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/pad.qcow2"><cookie name=" Session "></cookie></source><target dev="vde"></target></disk></devices></domain>`)
	if len(padded) != 1 || padded[0].Target != "vde" {
		t.Fatalf("padded name: %+v", padded)
	}
	untyped := disksWithoutNetworkCookie(`<domain><devices><disk device="disk"><source protocol="https" name="images/data.qcow2"><cookie name=""></cookie></source><target dev="vda"></target></disk></devices></domain>`)
	if untyped != nil {
		t.Fatal("omitted type is not a network disk")
	}
	missing := disksWithoutNetworkCookie(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/web.qcow2"><cookie></cookie></source><target dev="vda"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "vda" {
		t.Fatalf("omitted name: %+v", missing)
	}
	otherName := disksWithoutNetworkCookie(`<domain><devices><disk type="network" device="disk"><source protocol="http" name="images/web.qcow2"><cookie name="has space"></cookie></source><target dev="vda"></target></disk></devices></domain>`)
	if len(otherName) != 1 || otherName[0].Target != "vda" {
		t.Fatalf("invalid name: %+v", otherName)
	}
	query := disksWithoutNetworkCookie(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/ok.qcow2" query=""></source><target dev="vda"></target></disk></devices></domain>`)
	if query != nil {
		t.Fatal("network query is not the cookie")
	}
	protocol := disksWithoutNetworkCookie(`<domain><devices><disk type="network" device="disk"><source protocol="" name="images/data.qcow2"><cookie name=""></cookie></source><target dev="vda"></target></disk></devices></domain>`)
	if protocol != nil {
		t.Fatal("blank protocol is not http or https")
	}
	nested := disksWithoutNetworkCookie(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/ok.qcow2"><cookie name="session"><cookie name=""></cookie></cookie></source><target dev="vda"></target></disk></devices></domain>`)
	if nested != nil {
		t.Fatal("nested cookie")
	}
	outside := disksWithoutNetworkCookie(`<domain><disk type="network" device="disk"><source protocol="https" name="images/data.qcow2"><cookie name=""></cookie></source><target dev="vda"></target></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatal("disk outside devices")
	}
	other := disksWithoutNetworkCookie(`<domain><devices><filesystem><source protocol="https" name="share"><cookie name=""></cookie></source></filesystem><disk type="network" device="disk"><source protocol="http" name="images/ok.qcow2"><cookie name="ok"></cookie></source><target dev="vda"></target></disk></devices></domain>`)
	if other != nil {
		t.Fatal("filesystem cookie")
	}
	backing := disksWithoutNetworkCookie(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/ok.qcow2"><cookie name="session"></cookie></source><backingStore><source protocol="https" name="images/base.qcow2"><cookie name=""></cookie></source></backingStore><target dev="vda"></target></disk></devices></domain>`)
	if backing != nil {
		t.Fatal("backing cookie")
	}
	cookies := disksWithoutNetworkCookie(`<domain><devices><disk type="network" device="disk"><source protocol="https" name="images/web.qcow2"><cookies><cookie name=""></cookie></cookies></source><target dev="vda"></target></disk></devices></domain>`)
	if cookies != nil {
		t.Fatal("wrapped cookies element is not a direct source cookie")
	}
	if disksWithoutNetworkCookie("<not") != nil {
		t.Fatal("unreadable")
	}
	if disksWithoutNetworkCookie("  ") != nil {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersMissingDiskNetworkCookie(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskNetworkCookies": []missingDiskNetworkCookie{{Target: "vda", Source: "images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisknetworkcookie", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘网络 cookie", "cookie", "不显示名称和内容", "不改磁盘", "data-tip", "没有写明磁盘网络查询", "vda", "images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "name=\"") || strings.Contains(body, "session") || strings.Contains(body, "token") {
		t.Fatal("notice showed the cookie")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisknetworkcookie", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 http 或 https 网络数据盘已填写 cookie") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 cookie，没有 http 或 https 网络数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
