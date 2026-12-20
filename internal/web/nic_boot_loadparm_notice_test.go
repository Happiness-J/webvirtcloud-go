package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestNICsWithInvalidBootLoadparm(t *testing.T) {
	if nicsWithInvalidBootLoadparm(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without an interface was marked")
	}
	if nicsWithInvalidBootLoadparm(`<domain><devices><interface type="bridge"><mac address="52:54:00:11:22:33"/><model type="virtio"/><boot order="1"/></interface></devices></domain>`) != nil {
		t.Fatal("omitted loadparm was marked")
	}
	if nicsWithInvalidBootLoadparm(`<domain><devices><interface type="bridge"><mac address="52:54:00:11:22:33"/><boot order="1" loadparm="PROMPT 1"/></interface></devices></domain>`) != nil {
		t.Fatal("valid loadparm was marked")
	}
	empty := nicsWithInvalidBootLoadparm(`<domain><devices><interface type="bridge"><mac address="52:54:00:11:22:33"/><model type="virtio"/><boot order="1" loadparm=""/></interface></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "52:54:00:11:22:33" {
		t.Fatalf("empty loadparm = %+v", empty)
	}
	blank := nicsWithInvalidBootLoadparm(`<domain><devices><interface type="network"><model type="e1000e"/><boot loadparm="   "/></interface></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "e1000e" {
		t.Fatalf("blank loadparm = %+v", blank)
	}
	for _, value := range []string{"PROMPT 1", "1.2", "ABCDEFGH"} {
		if nicsWithInvalidBootLoadparm(`<domain><devices><interface type="bridge"><mac address="52:54:00:11:22:33"/><boot order="2" loadparm="`+value+`"/></interface></devices></domain>`) != nil {
			t.Fatalf("valid loadparm %q was marked", value)
		}
	}
	for _, value := range []string{"ABCDEFGHI", "bad_parm", "a/b", " lead", "trail "} {
		got := nicsWithInvalidBootLoadparm(`<domain><devices><interface type="bridge"><model type="virtio"/><boot loadparm="` + value + `"/></interface></devices></domain>`)
		if len(got) != 1 || got[0].Label != "virtio" {
			t.Fatalf("invalid loadparm %q = %+v", value, got)
		}
		if strings.Contains(got[0].Label, strings.TrimSpace(value)) {
			t.Fatalf("label leaked loadparm %q", value)
		}
	}
	unnamed := nicsWithInvalidBootLoadparm(`<domain><devices><interface><boot loadparm=""/></interface></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := nicsWithInvalidBootLoadparm(`<domain><devices><interface type="bridge"><mac address="52:54:00:aa:bb:cc"/><boot order="1" loadparm="OK"/></interface><interface type="network"><model type="virtio"><boot loadparm="nope"/></model></interface><interface type="ethernet"><boot loadparm="too-long"/></interface></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "ethernet" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if strings.Contains(mixed[0].Label, "too-long") {
		t.Fatal("mixed result leaked loadparm")
	}
	if nicsWithInvalidBootLoadparm(`<domain><devices><interface type="bridge"><model type="virtio"/></interface><disk device="disk"><boot order="1" loadparm=""/></disk></devices></domain>`) != nil {
		t.Fatal("a disk boot loadparm was treated as a NIC")
	}
	if nicsWithInvalidBootLoadparm(`<domain><devices><interface type="bridge"><boot order=""/></interface></devices></domain>`) != nil {
		t.Fatal("boot order without loadparm was treated as the loadparm")
	}
	if nicsWithInvalidBootLoadparm(`<domain><interface type="bridge"><boot loadparm=""/></interface></domain>`) != nil {
		t.Fatal("interface outside devices was marked")
	}
	if nicsWithInvalidBootLoadparm("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if nicsWithInvalidBootLoadparm("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingNICBootLoadparm(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingNICBootLoadparms": []missingNICBootLoadparm{{Label: "52:54:00:11:22:33"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicbootloadparm", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明网卡启动参数", "loadparm", "1 到 8 位", "不显示参数", "不改网卡", "data-tip", "没有写明网卡启动顺序", "52:54:00:11:22:33", "未写标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "PROMPT") || strings.Contains(body, "too-long") {
		t.Fatal("rendered notice showed a loadparm")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingnicbootloadparm", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些网卡已填写 boot loadparm") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "网卡启动参数已写成 1 到 8 位字母、数字、点或空格，没有填写 loadparm，没有网卡，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
