package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidBootLoadparm(t *testing.T) {
	if hostdevsWithInvalidBootLoadparm(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	if hostdevsWithInvalidBootLoadparm(`<domain><devices><hostdev mode="subsystem" type="pci" managed="yes"><source><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source><boot order="1"/></hostdev></devices></domain>`) != nil {
		t.Fatal("omitted loadparm was marked")
	}
	if hostdevsWithInvalidBootLoadparm(`<domain><devices><hostdev type="pci"><boot order="1" loadparm="PROMPT 1"/></hostdev></devices></domain>`) != nil {
		t.Fatal("valid loadparm was marked")
	}
	empty := hostdevsWithInvalidBootLoadparm(`<domain><devices><hostdev type="usb"><boot order="1" loadparm=""/></hostdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Type != "usb" {
		t.Fatalf("empty loadparm = %+v", empty)
	}
	blank := hostdevsWithInvalidBootLoadparm(`<domain><devices><hostdev type="  scsi  "><boot loadparm="   "/></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "scsi" {
		t.Fatalf("blank loadparm = %+v", blank)
	}
	for _, value := range []string{"PROMPT 1", "1.2", "ABCDEFGH"} {
		if hostdevsWithInvalidBootLoadparm(`<domain><devices><hostdev type="pci"><boot order="2" loadparm="`+value+`"/></hostdev></devices></domain>`) != nil {
			t.Fatalf("valid loadparm %q was marked", value)
		}
	}
	for _, value := range []string{"ABCDEFGHI", "bad_parm", "a/b", " lead", "trail "} {
		got := hostdevsWithInvalidBootLoadparm(`<domain><devices><hostdev type="pci"><boot loadparm="` + value + `"/></hostdev></devices></domain>`)
		if len(got) != 1 || got[0].Type != "pci" {
			t.Fatalf("invalid loadparm %q = %+v", value, got)
		}
		if strings.Contains(got[0].Type, strings.TrimSpace(value)) {
			t.Fatalf("type leaked loadparm %q", value)
		}
	}
	untyped := hostdevsWithInvalidBootLoadparm(`<domain><devices><hostdev><boot loadparm=""/></hostdev></devices></domain>`)
	if len(untyped) != 1 || untyped[0].Type != "" {
		t.Fatalf("untyped = %+v", untyped)
	}
	mixed := hostdevsWithInvalidBootLoadparm(`<domain><devices><hostdev type="pci"><boot order="1" loadparm="OK"/></hostdev><hostdev type="usb"><boot order="2"/></hostdev><hostdev type="scsi" startupPolicy="mandatory"><boot loadparm="too-long"/></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if strings.Contains(mixed[0].Type, "too-long") {
		t.Fatal("mixed result leaked loadparm")
	}
	nested := hostdevsWithInvalidBootLoadparm(`<domain><devices><hostdev type="pci"><source><boot loadparm=""/></source></hostdev></devices></domain>`)
	if nested != nil {
		t.Fatal("a nested boot element was treated as the host device loadparm")
	}
	if hostdevsWithInvalidBootLoadparm(`<domain><devices><hostdev type="pci"></hostdev><filesystem type="mount"><target dir="share"/><boot order="1" loadparm=""/></filesystem></devices></domain>`) != nil {
		t.Fatal("a filesystem boot loadparm was treated as a host device")
	}
	if hostdevsWithInvalidBootLoadparm(`<domain><devices><hostdev type="pci"><boot order=""/></hostdev></devices></domain>`) != nil {
		t.Fatal("boot order without loadparm was treated as the loadparm")
	}
	if hostdevsWithInvalidBootLoadparm(`<domain><hostdev type="pci"><boot loadparm=""/></hostdev></domain>`) != nil {
		t.Fatal("host device outside devices was marked")
	}
	if hostdevsWithInvalidBootLoadparm("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidBootLoadparm("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevBootLoadparm(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevBootLoadparms": []missingHostdevBootLoadparm{{Type: "pci"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevbootloadparm", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备启动参数", "loadparm", "1 到 8 位", "不显示参数", "不改设备", "data-tip", "没有写明直通设备启动顺序", "pci", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "PROMPT") || strings.Contains(body, "too-long") {
		t.Fatal("rendered notice showed a loadparm")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevbootloadparm", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 boot loadparm") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备启动参数已写成 1 到 8 位字母、数字、点或空格，没有填写 loadparm，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
