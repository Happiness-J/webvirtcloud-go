package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirfiltersWithoutVendor(t *testing.T) {
	if redirfiltersWithoutVendor(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a redirection filter was marked")
	}
	if redirfiltersWithoutVendor(`<domain><devices><redirfilter></redirfilter></devices></domain>`) {
		t.Fatal("filter without a usbdev rule was marked")
	}
	if redirfiltersWithoutVendor(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("usbdev without vendor was marked")
	}
	if !redirfiltersWithoutVendor(`<domain><devices><redirfilter><usbdev vendor=""></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("blank vendor was not marked")
	}
	if !redirfiltersWithoutVendor(`<domain><devices><redirfilter><usbdev vendor="  "></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("padded blank vendor was not marked")
	}
	for _, value := range []string{"gg", "0x", "0x12345", "12345", "0x0b10g", "0x-1", "-1.0", "yes"} {
		if !redirfiltersWithoutVendor(`<domain><devices><redirfilter><usbdev vendor="` + value + `"></usbdev></redirfilter></devices></domain>`) {
			t.Fatalf("invalid vendor %q was not marked", value)
		}
	}
	for _, value := range []string{"-1", "0", "a", "FFFF", "0x9", "0Xabcd", " 0x0B "} {
		if redirfiltersWithoutVendor(`<domain><devices><redirfilter><usbdev vendor="` + value + `"></usbdev></redirfilter></devices></domain>`) {
			t.Fatalf("known vendor %q was marked", value)
		}
	}
	if !redirfiltersWithoutVendor(`<domain><devices><redirfilter><usbdev vendor="1234"></usbdev><usbdev vendor="hub"></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("a second rule with an invalid vendor was not marked")
	}
	if redirfiltersWithoutVendor(`<domain><devices><redirdev type="spicevmc"></redirdev><hostdev><usbdev vendor="other"></usbdev></hostdev></devices></domain>`) {
		t.Fatal("redirection device or host device was marked as a filter")
	}
	if redirfiltersWithoutVendor("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if redirfiltersWithoutVendor("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingRedirfilterVendor(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirfilterVendor": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirfiltervendor", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向过滤厂商", "vendor", "0x", "-1", "不改设备", "data-tip", "没有写明 USB 重定向过滤类别"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirfiltervendor", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "过滤厂商已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
