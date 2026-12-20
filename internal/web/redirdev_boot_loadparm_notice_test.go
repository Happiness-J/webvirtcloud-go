package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidBootLoadparm(t *testing.T) {
	if redirdevsWithInvalidBootLoadparm(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidBootLoadparm(`<domain><devices><redirdev type="spicevmc" bus="usb"><boot order="1"></boot></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted loadparm was marked")
	}
	empty := redirdevsWithInvalidBootLoadparm(`<domain><devices><redirdev type="spicevmc" bus="usb"><boot order="1" loadparm=""></boot></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "spicevmc · usb" {
		t.Fatalf("empty loadparm: %+v", empty)
	}
	blank := redirdevsWithInvalidBootLoadparm(`<domain><devices><redirdev type="tcp"><boot loadparm="   "></boot></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "tcp" {
		t.Fatalf("blank loadparm: %+v", blank)
	}
	for _, value := range []string{"PROMPT 1", "1.2", "ABCDEFGH"} {
		if redirdevsWithInvalidBootLoadparm(`<domain><devices><redirdev type="unix" bus="usb"><boot order="2" loadparm="`+value+`"></boot></redirdev></devices></domain>`) != nil {
			t.Fatalf("valid loadparm %q was marked", value)
		}
	}
	for _, value := range []string{"ABCDEFGHI", "bad_parm", "a/b", " lead", "trail "} {
		got := redirdevsWithInvalidBootLoadparm(`<domain><devices><redirdev type="spicevmc" bus="usb"><boot loadparm="` + value + `"></boot></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "spicevmc · usb" {
			t.Fatalf("invalid loadparm %q: %+v", value, got)
		}
		if strings.Contains(got[0].Label, value) {
			t.Fatalf("label leaked loadparm %q", value)
		}
	}
	unnamed := redirdevsWithInvalidBootLoadparm(`<domain><devices><redirdev><boot loadparm=""></boot></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidBootLoadparm(`<domain><devices><redirdev type="spicevmc"><boot order="1" loadparm="OK"></boot></redirdev><redirdev type="tcp" bus="usb"><boot order="2"></boot></redirdev><redirdev type="unix"><boot loadparm="too-long"></boot></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid loadparm among devices: %+v", mixed)
	}
	if strings.Contains(mixed[0].Label, "too-long") {
		t.Fatal("mixed result leaked loadparm")
	}
	if redirdevsWithInvalidBootLoadparm(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><disk device="disk"><boot order="1" loadparm=""></boot></disk></devices></domain>`) != nil {
		t.Fatal("filter rule or disk was marked as a redirection device")
	}
	if redirdevsWithInvalidBootLoadparm(`<domain><devices><redirdev type="tcp" bus="usb"><boot order=""></boot></redirdev></devices></domain>`) != nil {
		t.Fatal("boot order without loadparm was treated as the loadparm")
	}
	if redirdevsWithInvalidBootLoadparm("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidBootLoadparm("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevBootLoadparm(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevBootLoadparms": []missingRedirdevBootLoadparm{{Label: "spicevmc · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevbootloadparm", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向启动参数", "loadparm", "1 到 8 位", "不显示参数", "不改设备", "data-tip", "没有写明 USB 重定向启动顺序", "spicevmc · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "PROMPT") || strings.Contains(body, "too-long") {
		t.Fatal("rendered notice showed a loadparm")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevbootloadparm", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "启动参数已写明或已省略") {
		t.Fatalf("quiet state: %s", rendered.String())
	}
}
