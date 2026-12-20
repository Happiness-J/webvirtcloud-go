package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithoutAlias(t *testing.T) {
	if disksWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	if disksWithoutAlias(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("omitted alias was marked")
	}
	if disksWithoutAlias(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><alias name="ua-disk.0"/></disk></devices></domain>`) != nil {
		t.Fatal("valid alias was marked")
	}
	empty := disksWithoutAlias(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda" bus="virtio"/><alias name=""/></disk></devices></domain>`)
	if len(empty) != 1 || empty[0].Target != "vda" || empty[0].Source != "/images/data.qcow2" {
		t.Fatalf("empty alias = %+v", empty)
	}
	blank := disksWithoutAlias(`<domain><devices><disk type="block" device="disk"><source dev="/dev/sdb"/><target dev="  vdb  "/><alias name="   "/></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "/dev/sdb" {
		t.Fatalf("blank alias = %+v", blank)
	}
	named := disksWithoutAlias(`<domain><devices><disk type="network" device="disk"><source name="pool/vol"/><target dev="vdc"/><alias name="bad alias"/></disk></devices></domain>`)
	if len(named) != 1 || named[0].Target != "vdc" || named[0].Source != "pool/vol" {
		t.Fatalf("network source = %+v", named)
	}
	missingName := disksWithoutAlias(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><alias></alias></disk></devices></domain>`)
	if len(missingName) != 1 || missingName[0].Target != "vda" || missingName[0].Source != "/images/data.qcow2" {
		t.Fatalf("missing name = %+v", missingName)
	}
	for _, value := range []string{"ua-disk.0", "disk_1", "Disk-A"} {
		if disksWithoutAlias(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><alias name="`+value+`"/></disk></devices></domain>`) != nil {
			t.Fatalf("valid alias %q was marked", value)
		}
	}
	for _, value := range []string{"disk 0", "a/b", " lead", "trail "} {
		got := disksWithoutAlias(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><alias name="` + value + `"/></disk></devices></domain>`)
		if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/data.qcow2" {
			t.Fatalf("invalid alias %q = %+v", value, got)
		}
		if strings.Contains(got[0].Target, strings.TrimSpace(value)) || strings.Contains(got[0].Source, strings.TrimSpace(value)) {
			t.Fatalf("label leaked alias %q", value)
		}
	}
	unnamed := disksWithoutAlias(`<domain><devices><disk device="disk"><alias name=""/></disk></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Target != "" || unnamed[0].Source != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	early := disksWithoutAlias(`<domain><devices><disk type="file" device="disk"><alias name="bad alias"/><source file="/images/late.qcow2"/><target dev="vdd"/></disk></devices></domain>`)
	if len(early) != 1 || early[0].Target != "vdd" || early[0].Source != "/images/late.qcow2" {
		t.Fatalf("alias before target = %+v", early)
	}
	mixed := disksWithoutAlias(`<domain><devices><disk type="file" device="disk"><source file="/images/a.qcow2"/><target dev="vda"/><alias name="ua-ok"/></disk><disk type="file" device="disk"><target dev="nested"><source file="/images/nested.qcow2"><alias name="nope"/></source></target></disk><disk type="file" device="disk"><source file="/images/c.qcow2"/><target dev="vdc"/><alias name="bad alias"/></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdc" || mixed[0].Source != "/images/c.qcow2" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if strings.Contains(mixed[0].Target, "bad alias") || strings.Contains(mixed[0].Source, "bad alias") {
		t.Fatal("mixed result leaked alias")
	}
	if disksWithoutAlias(`<domain><devices><disk type="file" device="cdrom"><source file="/images/boot.iso"/><target dev="sda"/><alias name=""/></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	if disksWithoutAlias(`<domain><devices><disk type="file"><source file="/images/data.qcow2"/><target dev="vda"/><alias name=""/></disk></devices></domain>`) != nil {
		t.Fatal("disk without a device kind was marked")
	}
	if disksWithoutAlias(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/></disk><interface type="bridge"><alias name=""/></interface></devices></domain>`) != nil {
		t.Fatal("an interface alias was treated as a disk")
	}
	if disksWithoutAlias(`<domain><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><alias name=""/></disk></domain>`) != nil {
		t.Fatal("disk outside devices was marked")
	}
	if disksWithoutAlias("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if disksWithoutAlias("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingDiskAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskAliases": []missingDiskAlias{{Target: "vda", Source: "/images/data.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskalias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘别名", "alias", "下划线", "不显示别名", "不改磁盘", "data-tip", "没有写明磁盘目标", "vda", "/images/data.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "ua-disk") || strings.Contains(body, "bad alias") {
		t.Fatal("rendered notice showed an alias")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskalias", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘已填写 alias") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "磁盘别名已由字母、数字、下划线、连字符或点组成，没有填写 alias，没有数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
