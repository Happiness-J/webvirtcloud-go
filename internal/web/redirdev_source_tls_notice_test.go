package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidSourceTLS(t *testing.T) {
	if redirdevsWithInvalidSourceTLS(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidSourceTLS(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" host="spice.example" service="4000"></source></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted tls was marked")
	}
	empty := redirdevsWithInvalidSourceTLS(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" tls=""></source></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "tcp · usb" {
		t.Fatalf("empty tls: %+v", empty)
	}
	blank := redirdevsWithInvalidSourceTLS(`<domain><devices><redirdev type="spicevmc"><source tls="   "></source></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "spicevmc" {
		t.Fatalf("blank tls: %+v", blank)
	}
	for _, value := range []string{"on", "YES", "true", "1", "yes "} {
		got := redirdevsWithInvalidSourceTLS(`<domain><devices><redirdev type="tcp" bus="usb"><source host="spice.example" service="4000" tls="` + value + `"></source></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "tcp · usb" {
			t.Fatalf("invalid tls %q was not marked: %+v", value, got)
		}
	}
	for _, value := range []string{"yes", "no"} {
		if redirdevsWithInvalidSourceTLS(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="bind" tls="`+value+`"></source></redirdev></devices></domain>`) != nil {
			t.Fatalf("tls %q was marked", value)
		}
	}
	unnamed := redirdevsWithInvalidSourceTLS(`<domain><devices><redirdev><source tls=""></source></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidSourceTLS(`<domain><devices><redirdev type="tcp"><source tls="yes"></source></redirdev><redirdev type="spicevmc" bus="usb"><source mode="connect"></source></redirdev><redirdev type="unix"><source tls="maybe"></source></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid tls among devices: %+v", mixed)
	}
	if redirdevsWithInvalidSourceTLS(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="tcp"><source tls="maybe"></source></serial></devices></domain>`) != nil {
		t.Fatal("filter rule or serial was marked as a redirection device")
	}
	if redirdevsWithInvalidSourceTLS("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidSourceTLS("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevSourceTLS(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevSourceTLSs": []missingRedirdevSourceTLS{{Label: "tcp · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourcetls", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向来源 TLS", "source", "tls", "yes", "no", "不改设备", "data-tip", "没有写明 USB 重定向日志追加", "tcp · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourcetls", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源 TLS 已写成 yes 或 no，或已省略") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
