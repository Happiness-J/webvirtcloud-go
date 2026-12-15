package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidBootOrder(t *testing.T) {
	if redirdevsWithInvalidBootOrder(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidBootOrder(`<domain><devices><redirdev type="spicevmc" bus="usb"><alias name="ua-redir"></alias></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted boot element was marked")
	}
	empty := redirdevsWithInvalidBootOrder(`<domain><devices><redirdev type="spicevmc" bus="usb"><boot order=""></boot></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "spicevmc · usb" {
		t.Fatalf("empty order: %+v", empty)
	}
	blank := redirdevsWithInvalidBootOrder(`<domain><devices><redirdev type="tcp"><boot order="  "></boot></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "tcp" {
		t.Fatalf("blank order: %+v", blank)
	}
	for _, value := range []string{"0", "-1", "+1", "1.5", "first", " 2 ", "01"} {
		got := redirdevsWithInvalidBootOrder(`<domain><devices><redirdev type="unix" bus="usb"><boot order="` + value + `"></boot></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "unix · usb" {
			t.Fatalf("invalid order %q was not marked: %+v", value, got)
		}
	}
	for _, value := range []string{"1", "2", "10"} {
		if redirdevsWithInvalidBootOrder(`<domain><devices><redirdev type="spicevmc" bus="usb"><alias name="ua-redir"></alias><boot order="`+value+`"></boot></redirdev></devices></domain>`) != nil {
			t.Fatalf("positive order %q was marked", value)
		}
	}
	unnamed := redirdevsWithInvalidBootOrder(`<domain><devices><redirdev><boot order=""></boot></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidBootOrder(`<domain><devices><redirdev type="spicevmc"><boot order="1"></boot></redirdev><redirdev type="tcp" bus="usb"></redirdev><redirdev type="unix"><boot order="no"></boot></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid order among devices: %+v", mixed)
	}
	if redirdevsWithInvalidBootOrder(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><disk device="disk"><boot order=""></boot></disk></devices></domain>`) != nil {
		t.Fatal("filter rule or disk was marked as a redirection device")
	}
	if redirdevsWithInvalidBootOrder("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidBootOrder("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevBootOrder(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevBootOrders": []missingRedirdevBootOrder{{Label: "spicevmc · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevbootorder", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向启动顺序", "boot", "order", "正整数", "不改设备", "data-tip", "没有写明 USB 重定向别名", "spicevmc · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevbootorder", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "启动顺序已写明或已省略") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
