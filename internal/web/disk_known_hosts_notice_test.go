package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutKnownHosts(t *testing.T) {
	if disksWithoutKnownHosts(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("empty devices")
	}
	if disksWithoutKnownHosts(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/web.qcow2"><knownHosts path="/etc/ssh/known_hosts"></knownHosts></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("absolute path")
	}
	if disksWithoutKnownHosts(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted knownHosts")
	}
	if disksWithoutKnownHosts(`<domain><devices><disk type="network" device="cdrom"><source protocol="ssh" name="images/boot.iso"><knownHosts path=""></knownHosts></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	if disksWithoutKnownHosts(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"><knownHosts path=""></knownHosts></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("file source")
	}
	got := disksWithoutKnownHosts(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/web.qcow2"><knownHosts path=""></knownHosts></source><target dev="vda"></target></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "images/web.qcow2" {
		t.Fatalf("empty path: %+v", got)
	}
	spaces := disksWithoutKnownHosts(`<domain><devices><disk type="NETWORK" device="lun"><source protocol="SSH" name="pool/vol"><knownHosts path="  "></knownHosts></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Target != "vdb" || spaces[0].Source != "pool/vol" {
		t.Fatalf("spaces: %+v", spaces)
	}
	http := disksWithoutKnownHosts(`<domain><devices><disk type="network" device="disk"><source protocol="http" name="images/data.qcow2"><knownHosts path=""></knownHosts></source><target dev="vdc"></target></disk></devices></domain>`)
	if http != nil {
		t.Fatal("other protocol")
	}
	nbd := disksWithoutKnownHosts(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/data.qcow2"><knownHosts path="/etc/ssh/known_hosts"></knownHosts></source><target dev="vdd"></target></disk></devices></domain>`)
	if nbd != nil {
		t.Fatal("nbd protocol")
	}
	trimmed := disksWithoutKnownHosts(`<domain><devices><disk type=" network " device="disk"><source protocol=" ssh " name="images/ok.qcow2"><knownHosts path="/run/known"></knownHosts></source><target dev="vda"></target></disk></devices></domain>`)
	if trimmed != nil {
		t.Fatalf("trimmed protocol name: %+v", trimmed)
	}
	relative := disksWithoutKnownHosts(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/rel.qcow2"><knownHosts path="known_hosts"></knownHosts></source><target dev="vde"></target></disk></devices></domain>`)
	if len(relative) != 1 || relative[0].Target != "vde" {
		t.Fatalf("relative path: %+v", relative)
	}
	padded := disksWithoutKnownHosts(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/pad.qcow2"><knownHosts path=" /run/known "></knownHosts></source><target dev="vdf"></target></disk></devices></domain>`)
	if len(padded) != 1 || padded[0].Target != "vdf" {
		t.Fatalf("padded path: %+v", padded)
	}
	untyped := disksWithoutKnownHosts(`<domain><devices><disk device="disk"><source protocol="ssh" name="images/data.qcow2"><knownHosts path=""></knownHosts></source><target dev="vda"></target></disk></devices></domain>`)
	if untyped != nil {
		t.Fatal("omitted type is not a network disk")
	}
	missing := disksWithoutKnownHosts(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/web.qcow2"><knownHosts></knownHosts></source><target dev="vda"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Target != "vda" {
		t.Fatalf("omitted path: %+v", missing)
	}
	host := disksWithoutKnownHosts(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/ok.qcow2"><host name="store.example"></host></source><target dev="vda"></target></disk></devices></domain>`)
	if host != nil {
		t.Fatal("disk host is not known hosts")
	}
	protocol := disksWithoutKnownHosts(`<domain><devices><disk type="network" device="disk"><source protocol="" name="images/data.qcow2"><knownHosts path=""></knownHosts></source><target dev="vda"></target></disk></devices></domain>`)
	if protocol != nil {
		t.Fatal("blank protocol is not ssh")
	}
	nested := disksWithoutKnownHosts(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/ok.qcow2"><knownHosts path="/run/known"><knownHosts path=""></knownHosts></knownHosts></source><target dev="vda"></target></disk></devices></domain>`)
	if nested != nil {
		t.Fatal("nested knownHosts")
	}
	outside := disksWithoutKnownHosts(`<domain><disk type="network" device="disk"><source protocol="ssh" name="images/data.qcow2"><knownHosts path=""></knownHosts></source><target dev="vda"></target></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatal("disk outside devices")
	}
	other := disksWithoutKnownHosts(`<domain><devices><filesystem><source protocol="ssh" name="share"><knownHosts path=""></knownHosts></source></filesystem><disk type="network" device="disk"><source protocol="ssh" name="images/ok.qcow2"><knownHosts path="/run/known"></knownHosts></source><target dev="vda"></target></disk></devices></domain>`)
	if other != nil {
		t.Fatal("filesystem knownHosts")
	}
	backing := disksWithoutKnownHosts(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/ok.qcow2"><knownHosts path="/run/known"></knownHosts></source><backingStore><source protocol="ssh" name="images/base.qcow2"><knownHosts path=""></knownHosts></source></backingStore><target dev="vda"></target></disk></devices></domain>`)
	if backing != nil {
		t.Fatal("backing knownHosts")
	}
	wrapped := disksWithoutKnownHosts(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/web.qcow2"><hosts><knownHosts path=""></knownHosts></hosts></source><target dev="vda"></target></disk></devices></domain>`)
	if wrapped != nil {
		t.Fatal("wrapped knownHosts is not a direct source child")
	}
	newline := disksWithoutKnownHosts(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/web.qcow2"><knownHosts path="/run/known&#10;"></knownHosts></source><target dev="vda"></target></disk></devices></domain>`)
	if len(newline) != 1 || newline[0].Target != "vda" {
		t.Fatalf("newline path: %+v", newline)
	}
	if disksWithoutKnownHosts("<not") != nil {
		t.Fatal("unreadable")
	}
	if disksWithoutKnownHosts("  ") != nil {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersMissingDiskKnownHosts(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskKnownHosts": []missingDiskKnownHosts{{Target: "vda", Source: "images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskknownhosts", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘已知主机", "knownHosts", "不显示路径", "不改磁盘", "data-tip", "没有写明磁盘主机", "vda", "images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "path=\"") || strings.Contains(body, "/etc/ssh") || strings.Contains(body, "known_hosts") {
		t.Fatal("notice showed the path")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskknownhosts", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 ssh 网络数据盘已填写 knownHosts") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 knownHosts，没有 ssh 网络数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
