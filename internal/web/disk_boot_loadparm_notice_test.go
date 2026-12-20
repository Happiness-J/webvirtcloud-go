package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestDisksWithInvalidBootLoadparm(t *testing.T) {
	if disksWithInvalidBootLoadparm(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a disk was marked")
	}
	if disksWithInvalidBootLoadparm(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><boot order="1"/></disk></devices></domain>`) != nil {
		t.Fatal("omitted loadparm was marked")
	}
	if disksWithInvalidBootLoadparm(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><boot order="1" loadparm="PROMPT 1"/></disk></devices></domain>`) != nil {
		t.Fatal("valid loadparm was marked")
	}
	empty := disksWithInvalidBootLoadparm(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda" bus="virtio"/><boot order="1" loadparm=""/></disk></devices></domain>`)
	if len(empty) != 1 || empty[0].Target != "vda" || empty[0].Source != "/images/data.qcow2" {
		t.Fatalf("empty loadparm = %+v", empty)
	}
	blank := disksWithInvalidBootLoadparm(`<domain><devices><disk type="block" device="disk"><source dev="/dev/sdb"/><target dev="  vdb  "/><boot loadparm="   "/></disk></devices></domain>`)
	if len(blank) != 1 || blank[0].Target != "vdb" || blank[0].Source != "/dev/sdb" {
		t.Fatalf("blank loadparm = %+v", blank)
	}
	named := disksWithInvalidBootLoadparm(`<domain><devices><disk type="network" device="disk"><source name="pool/vol"/><target dev="vdc"/><boot loadparm="bad_parm"/></disk></devices></domain>`)
	if len(named) != 1 || named[0].Target != "vdc" || named[0].Source != "pool/vol" {
		t.Fatalf("network source = %+v", named)
	}
	for _, value := range []string{"PROMPT 1", "1.2", "ABCDEFGH"} {
		if disksWithInvalidBootLoadparm(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><boot order="2" loadparm="`+value+`"/></disk></devices></domain>`) != nil {
			t.Fatalf("valid loadparm %q was marked", value)
		}
	}
	for _, value := range []string{"ABCDEFGHI", "bad_parm", "a/b", " lead", "trail "} {
		got := disksWithInvalidBootLoadparm(`<domain><devices><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><boot loadparm="` + value + `"/></disk></devices></domain>`)
		if len(got) != 1 || got[0].Target != "vda" || got[0].Source != "/images/data.qcow2" {
			t.Fatalf("invalid loadparm %q = %+v", value, got)
		}
		if strings.Contains(got[0].Target, strings.TrimSpace(value)) || strings.Contains(got[0].Source, strings.TrimSpace(value)) {
			t.Fatalf("label leaked loadparm %q", value)
		}
	}
	unnamed := disksWithInvalidBootLoadparm(`<domain><devices><disk device="disk"><boot loadparm=""/></disk></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Target != "" || unnamed[0].Source != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	early := disksWithInvalidBootLoadparm(`<domain><devices><disk type="file" device="disk"><boot loadparm="bad_parm"/><source file="/images/late.qcow2"/><target dev="vdd"/></disk></devices></domain>`)
	if len(early) != 1 || early[0].Target != "vdd" || early[0].Source != "/images/late.qcow2" {
		t.Fatalf("loadparm before target = %+v", early)
	}
	mixed := disksWithInvalidBootLoadparm(`<domain><devices><disk type="file" device="disk"><source file="/images/a.qcow2"/><target dev="vda"/><boot order="1" loadparm="OK"/></disk><disk type="file" device="disk"><target dev="nested"><source file="/images/nested.qcow2"><boot loadparm="nope"/></source></target></disk><disk type="file" device="disk"><source file="/images/c.qcow2"/><target dev="vdc"/><boot loadparm="too-long"/></disk></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Target != "vdc" || mixed[0].Source != "/images/c.qcow2" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if strings.Contains(mixed[0].Target, "too-long") || strings.Contains(mixed[0].Source, "too-long") {
		t.Fatal("mixed result leaked loadparm")
	}
	if disksWithInvalidBootLoadparm(`<domain><devices><disk type="file" device="cdrom"><source file="/images/boot.iso"/><target dev="sda"/><boot loadparm=""/></disk></devices></domain>`) != nil {
		t.Fatal("optical disk was marked")
	}
	if disksWithInvalidBootLoadparm(`<domain><devices><disk type="file"><source file="/images/data.qcow2"/><target dev="vda"/><boot loadparm=""/></disk></devices></domain>`) != nil {
		t.Fatal("disk without a device kind was marked")
	}
	if disksWithInvalidBootLoadparm(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><boot order=""/></disk><interface type="bridge"><boot order="1" loadparm=""/></interface></devices></domain>`) != nil {
		t.Fatal("an interface boot loadparm was treated as a disk")
	}
	if disksWithInvalidBootLoadparm(`<domain><devices><disk type="file" device="disk"><source file="/images/ok.qcow2"/><target dev="vda"/><boot order=""/></disk></devices></domain>`) != nil {
		t.Fatal("boot order without loadparm was treated as the loadparm")
	}
	if disksWithInvalidBootLoadparm(`<domain><disk type="file" device="disk"><source file="/images/data.qcow2"/><target dev="vda"/><boot loadparm=""/></disk></domain>`) != nil {
		t.Fatal("disk outside devices was marked")
	}
	if disksWithInvalidBootLoadparm("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if disksWithInvalidBootLoadparm("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingDiskBootLoadparm(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingDiskBootLoadparms": []missingDiskBootLoadparm{{Target: "vda", Source: "/images/data.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskbootloadparm", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明磁盘启动参数", "loadparm", "1 到 8 位", "不显示参数", "不改磁盘", "data-tip", "没有写明磁盘引导顺序", "vda", "/images/data.qcow2", "未写目标"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "PROMPT") || strings.Contains(body, "too-long") {
		t.Fatal("rendered notice showed a loadparm")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingdiskbootloadparm", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些数据盘已填写 boot loadparm") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "磁盘启动参数已写成 1 到 8 位字母、数字、点或空格，没有填写 loadparm，没有数据盘，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
