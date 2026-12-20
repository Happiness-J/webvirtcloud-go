package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidProtocol(t *testing.T) {
	if redirdevsWithInvalidProtocol(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidProtocol(`<domain><devices><redirdev type="spicevmc" bus="usb"><source mode="bind"></source></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted protocol type was marked")
	}
	empty := redirdevsWithInvalidProtocol(`<domain><devices><redirdev type="spicevmc" bus="usb"><protocol type=""></protocol></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "spicevmc · usb" {
		t.Fatalf("empty protocol: %+v", empty)
	}
	blank := redirdevsWithInvalidProtocol(`<domain><devices><redirdev type="tcp"><protocol></protocol></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "tcp" {
		t.Fatalf("missing protocol type: %+v", blank)
	}
	for _, value := range []string{"udp", "spice", "other", " raw"} {
		got := redirdevsWithInvalidProtocol(`<domain><devices><redirdev type="unix" bus="usb"><protocol type="` + value + `"></protocol></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "unix · usb" {
			t.Fatalf("invalid protocol %q was not marked: %+v", value, got)
		}
	}
	for _, value := range []string{"raw", "telnet", "telnets", "tls", "Raw", "TELNET"} {
		if redirdevsWithInvalidProtocol(`<domain><devices><redirdev type="spicevmc" bus="usb"><source mode="bind"></source><protocol type="`+value+`"></protocol></redirdev></devices></domain>`) != nil {
			t.Fatalf("known protocol %q was marked", value)
		}
	}
	unnamed := redirdevsWithInvalidProtocol(`<domain><devices><redirdev><protocol type=""></protocol></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidProtocol(`<domain><devices><redirdev type="spicevmc"><protocol type="raw"></protocol></redirdev><redirdev type="tcp" bus="usb"></redirdev><redirdev type="unix"><protocol type="no"></protocol></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid protocol among devices: %+v", mixed)
	}
	if redirdevsWithInvalidProtocol(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="tcp"><protocol type=""></protocol></serial></devices></domain>`) != nil {
		t.Fatal("filter rule or serial was marked as a redirection device")
	}
	if redirdevsWithInvalidProtocol("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidProtocol("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevProtocol(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevProtocols": []missingRedirdevProtocol{{Label: "spicevmc · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevprotocol", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向协议", "protocol", "type", "raw", "telnet", "telnets", "tls", "不改设备", "data-tip", "没有写明 USB 重定向来源模式", "spicevmc · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevprotocol", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "协议已写明或已省略") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
