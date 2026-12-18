package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutNBDReconnect(t *testing.T) {
	if disksWithoutNBDReconnect(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("empty devices")
	}
	if disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2"><reconnect enabled="yes"></reconnect></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("enabled yes")
	}
	if disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2"><reconnect enabled="no"></reconnect></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("enabled no")
	}
	if disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2"><reconnect delay="0"></reconnect></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("delay zero")
	}
	if disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2"><reconnect delay=" 15 "></reconnect></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("trimmed delay")
	}
	if disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2"></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("omitted reconnect")
	}
	if disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="cdrom"><source protocol="nbd" name="images/boot.iso"><reconnect enabled=""></reconnect></source><target dev="sda"></target></disk></devices></domain>`) != nil {
		t.Fatal("optical disk")
	}
	if disksWithoutNBDReconnect(`<domain><devices><disk type="file" device="disk"><source file="/images/web.qcow2"><reconnect enabled=""></reconnect></source><target dev="vda"></target></disk></devices></domain>`) != nil {
		t.Fatal("file source")
	}
	got := disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2"><reconnect enabled=""></reconnect></source><target dev="vda"></target></disk></devices></domain>`)
	if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "images/web.qcow2" {
		t.Fatalf("empty enabled: %+v", got)
	}
	spaces := disksWithoutNBDReconnect(`<domain><devices><disk type="NETWORK" device="lun"><source protocol="NBD" name="pool/vol"><reconnect enabled="  "></reconnect></source><target dev="vdb"></target></disk></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Target != "vdb" || spaces[0].Source != "pool/vol" {
		t.Fatalf("spaces: %+v", spaces)
	}
	ssh := disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="ssh" name="images/data.qcow2"><reconnect enabled=""></reconnect></source><target dev="vdc"></target></disk></devices></domain>`)
	if ssh != nil {
		t.Fatal("other protocol")
	}
	trimmed := disksWithoutNBDReconnect(`<domain><devices><disk type=" network " device="disk"><source protocol=" nbd " name="images/ok.qcow2"><reconnect delay="8"></reconnect></source><target dev="vda"></target></disk></devices></domain>`)
	if trimmed != nil {
		t.Fatalf("trimmed protocol name: %+v", trimmed)
	}
	both := disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/both.qcow2"><reconnect enabled="yes" delay="5"></reconnect></source><target dev="vde"></target></disk></devices></domain>`)
	if len(both) != 1 || both[0].Target != "vde" || both[0].Source != "images/both.qcow2" {
		t.Fatalf("both attributes: %+v", both)
	}
	neither := disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/none.qcow2"><reconnect></reconnect></source><target dev="vdf"></target></disk></devices></domain>`)
	if len(neither) != 1 || neither[0].Target != "vdf" {
		t.Fatalf("neither attribute: %+v", neither)
	}
	badSwitch := disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/bad.qcow2"><reconnect enabled="maybe"></reconnect></source><target dev="vdg"></target></disk></devices></domain>`)
	if len(badSwitch) != 1 || badSwitch[0].Target != "vdg" {
		t.Fatalf("bad switch: %+v", badSwitch)
	}
	badDelay := disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/bad.qcow2"><reconnect delay="soon"></reconnect></source><target dev="vdh"></target></disk></devices></domain>`)
	if len(badDelay) != 1 || badDelay[0].Target != "vdh" {
		t.Fatalf("bad delay: %+v", badDelay)
	}
	emptyDelay := disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/bad.qcow2"><reconnect delay=""></reconnect></source><target dev="vdi"></target></disk></devices></domain>`)
	if len(emptyDelay) != 1 || emptyDelay[0].Target != "vdi" {
		t.Fatalf("empty delay: %+v", emptyDelay)
	}
	negative := disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/bad.qcow2"><reconnect delay="-1"></reconnect></source><target dev="vdj"></target></disk></devices></domain>`)
	if len(negative) != 1 || negative[0].Target != "vdj" {
		t.Fatalf("negative delay: %+v", negative)
	}
	paddedSwitch := disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/pad.qcow2"><reconnect enabled=" yes "></reconnect></source><target dev="vdk"></target></disk></devices></domain>`)
	if len(paddedSwitch) != 1 || paddedSwitch[0].Target != "vdk" {
		t.Fatalf("padded switch: %+v", paddedSwitch)
	}
	untyped := disksWithoutNBDReconnect(`<domain><devices><disk device="disk"><source protocol="nbd" name="images/data.qcow2"><reconnect enabled=""></reconnect></source><target dev="vda"></target></disk></devices></domain>`)
	if untyped != nil {
		t.Fatal("omitted disk type")
	}
	missing := disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2"><reconnect></reconnect></source><target dev="vda"></target></disk></devices></domain>`)
	if len(missing) != 1 || missing[0].Source != "images/web.qcow2" {
		t.Fatalf("empty element: %+v", missing)
	}
	hostname := disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/ok.qcow2" tlsHostname=""></source><target dev="vda"></target></disk></devices></domain>`)
	if hostname != nil {
		t.Fatal("tls hostname is not the reconnect")
	}
	protocol := disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="" name="images/data.qcow2"><reconnect enabled=""></reconnect></source><target dev="vda"></target></disk></devices></domain>`)
	if protocol != nil {
		t.Fatal("blank protocol")
	}
	nested := disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/ok.qcow2"><reconnect delay="1"><reconnect enabled=""></reconnect></reconnect></source><target dev="vda"></target></disk></devices></domain>`)
	if nested != nil {
		t.Fatal("nested reconnect")
	}
	outside := disksWithoutNBDReconnect(`<domain><disk type="network" device="disk"><source protocol="nbd" name="images/data.qcow2"><reconnect enabled=""></reconnect></source><target dev="vda"></target></disk><devices></devices></domain>`)
	if outside != nil {
		t.Fatal("disk outside devices")
	}
	other := disksWithoutNBDReconnect(`<domain><devices><interface type="vhostuser"><source path="/run/sock"><reconnect enabled=""></reconnect></source></interface><disk type="network" device="disk"><source protocol="nbd" name="images/ok.qcow2"><reconnect delay="2"></reconnect></source><target dev="vda"></target></disk></devices></domain>`)
	if other != nil {
		t.Fatal("interface reconnect")
	}
	backing := disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/ok.qcow2"><reconnect delay="3"></reconnect></source><backingStore><source protocol="nbd" name="images/base.qcow2"><reconnect enabled=""></reconnect></source></backingStore><target dev="vda"></target></disk></devices></domain>`)
	if backing != nil {
		t.Fatal("backing reconnect")
	}
	wrapped := disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2"><hosts><reconnect enabled=""></reconnect></hosts></source><target dev="vda"></target></disk></devices></domain>`)
	if wrapped != nil {
		t.Fatal("wrapped reconnect is not a direct source child")
	}
	laterValid := disksWithoutNBDReconnect(`<domain><devices><disk type="network" device="disk"><source protocol="nbd" name="images/web.qcow2"><reconnect enabled=""><reconnect></reconnect></reconnect><reconnect delay="4"></reconnect></source><target dev="vdl"></target></disk></devices></domain>`)
	if len(laterValid) != 1 || laterValid[0].Target != "vdl" {
		t.Fatalf("an invalid reconnect stays marked beside a later usable one: %+v", laterValid)
	}
	if disksWithoutNBDReconnect("<not") != nil {
		t.Fatal("unreadable")
	}
	if disksWithoutNBDReconnect("  ") != nil {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersMissingDiskNBDReconnect(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskNBDReconnects": []missingDiskNBDReconnect{{Target: "vda", Source: "images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisknbdreconnect", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘重连", "reconnect", "不显示开关和秒数", "不改磁盘", "data-tip", "没有写明磁盘 TLS 主机名", "vda", "images/web.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "enabled=") || strings.Contains(body, "delay=") || strings.Contains(body, ">yes<") || strings.Contains(body, ">no<") {
		t.Fatal("notice showed the reconnect")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdisknbdreconnect", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 nbd 网络数据盘已填写 reconnect") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 reconnect，没有 nbd 网络数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
