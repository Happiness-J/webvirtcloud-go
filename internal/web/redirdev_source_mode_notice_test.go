package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidSourceMode(t *testing.T) {
	if redirdevsWithInvalidSourceMode(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidSourceMode(`<domain><devices><redirdev type="spicevmc" bus="usb"><boot order="1"></boot></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted source element was marked")
	}
	empty := redirdevsWithInvalidSourceMode(`<domain><devices><redirdev type="spicevmc" bus="usb"><source mode=""></source></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "spicevmc · usb" {
		t.Fatalf("empty mode: %+v", empty)
	}
	blank := redirdevsWithInvalidSourceMode(`<domain><devices><redirdev type="tcp"><source></source></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "tcp" {
		t.Fatalf("missing mode: %+v", blank)
	}
	for _, value := range []string{"listen", "client", "other", " bind"} {
		got := redirdevsWithInvalidSourceMode(`<domain><devices><redirdev type="unix" bus="usb"><source mode="` + value + `"></source></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "unix · usb" {
			t.Fatalf("invalid mode %q was not marked: %+v", value, got)
		}
	}
	for _, value := range []string{"bind", "connect", "server", "Bind", "CONNECT"} {
		if redirdevsWithInvalidSourceMode(`<domain><devices><redirdev type="spicevmc" bus="usb"><boot order="1"></boot><source mode="`+value+`"></source></redirdev></devices></domain>`) != nil {
			t.Fatalf("known mode %q was marked", value)
		}
	}
	unnamed := redirdevsWithInvalidSourceMode(`<domain><devices><redirdev><source mode=""></source></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidSourceMode(`<domain><devices><redirdev type="spicevmc"><source mode="bind"></source></redirdev><redirdev type="tcp" bus="usb"></redirdev><redirdev type="unix"><source mode="no"></source></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid mode among devices: %+v", mixed)
	}
	if redirdevsWithInvalidSourceMode(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="unix"><source mode=""></source></serial></devices></domain>`) != nil {
		t.Fatal("filter rule or serial was marked as a redirection device")
	}
	if redirdevsWithInvalidSourceMode("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidSourceMode("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevSourceMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevSourceModes": []missingRedirdevSourceMode{{Label: "spicevmc · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourcemode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向来源模式", "source", "mode", "bind", "connect", "server", "不改设备", "data-tip", "没有写明 USB 重定向启动顺序", "spicevmc · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourcemode", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源模式已写明或已省略") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
