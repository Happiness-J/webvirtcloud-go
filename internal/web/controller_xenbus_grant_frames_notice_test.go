package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestXenbusControllersWithoutGrantFrames(t *testing.T) {
	if xenbusControllersWithoutGrantFrames(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no controller")
	}
	if xenbusControllersWithoutGrantFrames(`<domain><devices><controller type="xenbus" index="0"></controller></devices></domain>`) != nil {
		t.Fatal("omitted maxGrantFrames")
	}
	if xenbusControllersWithoutGrantFrames(`<domain><devices><controller type="usb" index="0"><master startport=""></master></controller></devices></domain>`) != nil {
		t.Fatal("usb start port")
	}
	if xenbusControllersWithoutGrantFrames(`<domain><devices><controller type="pci" index="1" maxGrantFrames=""></controller></devices></domain>`) != nil {
		t.Fatal("pci controller frames")
	}
	got := xenbusControllersWithoutGrantFrames(`<domain><devices><controller type="xenbus" index="0" maxGrantFrames=""></controller></devices></domain>`)
	if len(got) != 1 || got[0].Type != "xenbus" || got[0].Index != "0" {
		t.Fatalf("empty frames: %+v", got)
	}
	blank := xenbusControllersWithoutGrantFrames(`<domain><devices><controller type="xenbus" index="1" maxGrantFrames="  "></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "xenbus" || blank[0].Index != "1" {
		t.Fatalf("blank frames: %+v", blank)
	}
	bad := xenbusControllersWithoutGrantFrames(`<domain><devices><controller type="xenbus" index="2" maxGrantFrames="many"></controller></devices></domain>`)
	if len(bad) != 1 || bad[0].Index != "2" {
		t.Fatalf("text frames: %+v", bad)
	}
	negative := xenbusControllersWithoutGrantFrames(`<domain><devices><controller type="xenbus" index="3" maxGrantFrames="-1"></controller></devices></domain>`)
	if len(negative) != 1 || negative[0].Index != "3" {
		t.Fatalf("negative frames: %+v", negative)
	}
	hex := xenbusControllersWithoutGrantFrames(`<domain><devices><controller type="xenbus" index="4" maxGrantFrames="0x8"></controller></devices></domain>`)
	if len(hex) != 1 || hex[0].Index != "4" {
		t.Fatalf("hex frames: %+v", hex)
	}
	sign := xenbusControllersWithoutGrantFrames(`<domain><devices><controller type="xenbus" index="5" maxGrantFrames="+1"></controller></devices></domain>`)
	if len(sign) != 1 || sign[0].Index != "5" {
		t.Fatalf("signed frames: %+v", sign)
	}
	nested := xenbusControllersWithoutGrantFrames(`<domain><devices><controller type="xenbus" index="6"><target maxGrantFrames="bad"></target></controller><controller type="xenbus" index="8" maxEventChannels="" maxGrantFrames="2"></controller></devices></domain>`)
	if nested != nil {
		t.Fatalf("nested or valid frames: %+v", nested)
	}
	outside := xenbusControllersWithoutGrantFrames(`<domain><controller type="xenbus" index="7" maxGrantFrames=""></controller><devices></devices></domain>`)
	if outside != nil {
		t.Fatalf("controller outside devices: %+v", outside)
	}
	for _, frames := range []string{"0", "1", " 8 ", "31"} {
		if xenbusControllersWithoutGrantFrames(`<domain><devices><controller type="xenbus" index="0" maxGrantFrames="`+frames+`"></controller></devices></domain>`) != nil {
			t.Fatalf("valid frames %q were marked", frames)
		}
	}
	mixed := xenbusControllersWithoutGrantFrames(`<domain><devices><controller type="xenbus" index="0" maxGrantFrames="16"></controller><controller type="usb" index="1" maxGrantFrames=""></controller><controller type=" XENBUS " index="2" maxGrantFrames=""></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "XENBUS" || mixed[0].Index != "2" {
		t.Fatalf("mixed: %+v", mixed)
	}
	untyped := xenbusControllersWithoutGrantFrames(`<domain><devices><controller maxGrantFrames=""></controller></devices></domain>`)
	if untyped != nil {
		t.Fatalf("controller without type: %+v", untyped)
	}
	if xenbusControllersWithoutGrantFrames("<not") != nil {
		t.Fatal("unreadable definition")
	}
	if xenbusControllersWithoutGrantFrames("  ") != nil {
		t.Fatal("blank definition")
	}
}

func TestVMDetailRendersMissingXenbusGrantFrames(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingXenbusGrantFrames": []missingXenbusGrantFrames{{Type: "xenbus", Index: "0"}, {Index: "2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingxenbusgrantframes", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 xenbus 控制器授权帧", "xenbus", "maxGrantFrames", "不显示帧数", "不改控制器", "data-tip", "没有写明 USB 控制器起始端口", "0", "未写类型", "2"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingxenbusgrantframes", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 xenbus 控制器已填写 maxGrantFrames") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有填写 maxGrantFrames，不是 xenbus，没有控制器，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
