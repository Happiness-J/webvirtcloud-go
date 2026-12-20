package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestXenbusControllersWithoutEventChannels(t *testing.T) {
	if xenbusControllersWithoutEventChannels(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no controllers")
	}
	if xenbusControllersWithoutEventChannels(`<domain><devices><controller type="xenbus" index="0"></controller></devices></domain>`) != nil {
		t.Fatal("omitted maxEventChannels")
	}
	if xenbusControllersWithoutEventChannels(`<domain><devices><controller type="xenbus" index="0" maxGrantFrames=""></controller></devices></domain>`) != nil {
		t.Fatal("grant frames are not event channels")
	}
	if xenbusControllersWithoutEventChannels(`<domain><devices><controller type="usb" index="0" maxEventChannels=""></controller></devices></domain>`) != nil {
		t.Fatal("usb controller")
	}
	got := xenbusControllersWithoutEventChannels(`<domain><devices><controller type="xenbus" index="0" maxEventChannels=""></controller></devices></domain>`)
	if len(got) != 1 || got[0].Type != "xenbus" || got[0].Index != "0" {
		t.Fatalf("empty: %+v", got)
	}
	blank := xenbusControllersWithoutEventChannels(`<domain><devices><controller type="xenbus" index="1" maxEventChannels="  "></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Index != "1" {
		t.Fatalf("blank: %+v", blank)
	}
	bad := xenbusControllersWithoutEventChannels(`<domain><devices><controller type="xenbus" index="2" maxEventChannels="many"></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Index != "2" {
		t.Fatalf("word: %+v", bad)
	}
	negative := xenbusControllersWithoutEventChannels(`<domain><devices><controller type="xenbus" index="3" maxEventChannels="-1"></controller></devices></domain>`)
	if len(negative) != 1 || negative[0].Index != "3" {
		t.Fatalf("negative: %+v", negative)
	}
	hex := xenbusControllersWithoutEventChannels(`<domain><devices><controller type="xenbus" index="4" maxEventChannels="0x8"></controller></devices></domain>`)
	if len(hex) != 1 || hex[0].Index != "4" {
		t.Fatalf("hex: %+v", hex)
	}
	sign := xenbusControllersWithoutEventChannels(`<domain><devices><controller type="xenbus" index="5" maxEventChannels="+1"></controller></devices></domain>`)
	if len(sign) != 1 || sign[0].Index != "5" {
		t.Fatalf("sign: %+v", sign)
	}
	nested := xenbusControllersWithoutEventChannels(`<domain><devices><controller type="xenbus" index="6"><target maxEventChannels="bad"></target></controller><controller type="xenbus" index="8" maxGrantFrames="" maxEventChannels="2"></controller></devices></domain>`)
	if nested != nil {
		t.Fatalf("nested or valid: %+v", nested)
	}
	outside := xenbusControllersWithoutEventChannels(`<domain><controller type="xenbus" index="7" maxEventChannels=""></controller><devices></devices></domain>`)
	if outside != nil {
		t.Fatalf("outside devices: %+v", outside)
	}
	for _, channels := range []string{"0", "1", "2048"} {
		if xenbusControllersWithoutEventChannels(`<domain><devices><controller type="xenbus" index="0" maxEventChannels="`+channels+`"></controller></devices></domain>`) != nil {
			t.Fatalf("valid %s", channels)
		}
	}
	mixed := xenbusControllersWithoutEventChannels(`<domain><devices><controller type="xenbus" index="0" maxEventChannels="16"></controller><controller type="usb" index="1" maxEventChannels=""></controller><controller type=" XENBUS " index="2" maxEventChannels=""></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "XENBUS" || mixed[0].Index != "2" {
		t.Fatalf("mixed: %+v", mixed)
	}
	untyped := xenbusControllersWithoutEventChannels(`<domain><devices><controller maxEventChannels=""></controller></devices></domain>`)
	if untyped != nil {
		t.Fatalf("untyped: %+v", untyped)
	}
	if xenbusControllersWithoutEventChannels("<not") != nil {
		t.Fatal("broken xml")
	}
	if xenbusControllersWithoutEventChannels("  ") != nil {
		t.Fatal("blank definition")
	}
}

func TestVMDetailRendersMissingXenbusEventChannels(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingXenbusEventChannels": []missingXenbusEventChannels{{Type: "xenbus", Index: "0"}, {Index: "2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingxenbuseventchannels", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 xenbus 控制器事件通道", "xenbus", "maxEventChannels", "不显示通道数", "不改控制器", "data-tip", "没有写明 xenbus 控制器授权帧", "0", "未写类型", "2"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "maxGrantFrames") {
		t.Fatal("notice showed grant frames")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingxenbuseventchannels", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 xenbus 控制器已填写 maxEventChannels") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 maxEventChannels，不是 xenbus，没有控制器，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
