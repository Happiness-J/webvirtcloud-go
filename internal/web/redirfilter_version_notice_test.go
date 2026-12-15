package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirfiltersWithoutVersion(t *testing.T) {
	if redirfiltersWithoutVersion(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a redirection filter was marked")
	}
	if redirfiltersWithoutVersion(`<domain><devices><redirfilter></redirfilter></devices></domain>`) {
		t.Fatal("filter without a usbdev rule was marked")
	}
	if redirfiltersWithoutVersion(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("usbdev without version was marked")
	}
	if !redirfiltersWithoutVersion(`<domain><devices><redirfilter><usbdev version=""></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("blank version was not marked")
	}
	if !redirfiltersWithoutVersion(`<domain><devices><redirfilter><usbdev version="  "></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("padded blank version was not marked")
	}
	for _, value := range []string{"1", "1.", ".1", "1.2.3", "01.2.3", "123.4", "1.234", "v1.0", "0x1.0", "-1.0", "yes"} {
		if !redirfiltersWithoutVersion(`<domain><devices><redirfilter><usbdev version="` + value + `"></usbdev></redirfilter></devices></domain>`) {
			t.Fatalf("invalid version %q was not marked", value)
		}
	}
	for _, value := range []string{"-1", "1.0", "2.00", "01.2", "12.34", " 3.1 "} {
		if redirfiltersWithoutVersion(`<domain><devices><redirfilter><usbdev version="` + value + `"></usbdev></redirfilter></devices></domain>`) {
			t.Fatalf("known version %q was marked", value)
		}
	}
	if !redirfiltersWithoutVersion(`<domain><devices><redirfilter><usbdev version="1.0"></usbdev><usbdev version="hub"></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("a second rule with an invalid version was not marked")
	}
	if redirfiltersWithoutVersion(`<domain><devices><redirdev type="spicevmc"></redirdev><hostdev><usbdev version="other"></usbdev></hostdev></devices></domain>`) {
		t.Fatal("redirection device or host device was marked as a filter")
	}
	if redirfiltersWithoutVersion("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if redirfiltersWithoutVersion("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingRedirfilterVersion(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirfilterVersion": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirfilterversion", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向过滤版本", "version", "-1", "不改设备", "data-tip", "没有写明 USB 重定向过滤产品"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirfilterversion", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "过滤版本已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
