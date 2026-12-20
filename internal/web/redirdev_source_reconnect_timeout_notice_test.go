package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidSourceReconnectTimeout(t *testing.T) {
	if redirdevsWithInvalidSourceReconnectTimeout(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidSourceReconnectTimeout(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" host="spice.example" service="4000" slave="0"></source></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted reconnect was marked")
	}
	if redirdevsWithInvalidSourceReconnectTimeout(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect"><reconnect enabled="yes"></reconnect></source></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted timeout was marked")
	}
	empty := redirdevsWithInvalidSourceReconnectTimeout(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect"><reconnect enabled="yes" timeout=""></reconnect></source></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "tcp · usb" {
		t.Fatalf("empty timeout: %+v", empty)
	}
	blank := redirdevsWithInvalidSourceReconnectTimeout(`<domain><devices><redirdev type="spicevmc"><source><reconnect timeout="   "></reconnect></source></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "spicevmc" {
		t.Fatalf("blank timeout: %+v", blank)
	}
	for _, value := range []string{"-1", "1.5", "one", "01a", "+2"} {
		got := redirdevsWithInvalidSourceReconnectTimeout(`<domain><devices><redirdev type="tcp" bus="usb"><source host="spice.example" service="4000"><reconnect enabled="no" timeout="` + value + `"></reconnect></source></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "tcp · usb" {
			t.Fatalf("invalid timeout %q was not marked: %+v", value, got)
		}
	}
	for _, value := range []string{"0", "1", "12", " 3 "} {
		if redirdevsWithInvalidSourceReconnectTimeout(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="bind"><reconnect enabled="yes" timeout="`+value+`"></reconnect></source></redirdev></devices></domain>`) != nil {
			t.Fatalf("timeout %q was marked", value)
		}
	}
	unnamed := redirdevsWithInvalidSourceReconnectTimeout(`<domain><devices><redirdev><source><reconnect timeout=""></reconnect></source></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidSourceReconnectTimeout(`<domain><devices><redirdev type="tcp"><source><reconnect enabled="yes" timeout="0"></reconnect></source></redirdev><redirdev type="spicevmc" bus="usb"><source mode="connect"><reconnect enabled=""></reconnect></source></redirdev><redirdev type="unix"><source><reconnect timeout="maybe"></reconnect></source></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid timeout among devices: %+v", mixed)
	}
	if redirdevsWithInvalidSourceReconnectTimeout(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="tcp"><source><reconnect timeout=""></reconnect></source></serial></devices></domain>`) != nil {
		t.Fatal("filter rule or serial was marked as a redirection device")
	}
	if redirdevsWithInvalidSourceReconnectTimeout(`<domain><devices><redirdev type="tcp" bus="usb"><source slave="maybe"></source><reconnect enabled="yes" timeout=""></reconnect></redirdev></devices></domain>`) != nil {
		t.Fatal("source slave or sibling reconnect was treated as the source reconnect timeout")
	}
	if redirdevsWithInvalidSourceReconnectTimeout("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidSourceReconnectTimeout("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevSourceReconnectTimeout(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevSourceReconnectTimeouts": []missingRedirdevSourceReconnectTimeout{{Label: "tcp · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourcereconnecttimeout", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向来源重连等待", "source", "reconnect", "timeout", "非负整数", "不改设备", "data-tip", "没有写明 USB 重定向来源重连", "tcp · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourcereconnecttimeout", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源重连等待的 timeout 已写成非负整数，或已省略 timeout") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
