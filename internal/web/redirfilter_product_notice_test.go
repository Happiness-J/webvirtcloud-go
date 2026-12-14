package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirfiltersWithoutProduct(t *testing.T) {
	if redirfiltersWithoutProduct(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a redirection filter was marked")
	}
	if redirfiltersWithoutProduct(`<domain><devices><redirfilter></redirfilter></devices></domain>`) {
		t.Fatal("filter without a usbdev rule was marked")
	}
	if redirfiltersWithoutProduct(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("usbdev without product was marked")
	}
	if !redirfiltersWithoutProduct(`<domain><devices><redirfilter><usbdev product=""></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("blank product was not marked")
	}
	if !redirfiltersWithoutProduct(`<domain><devices><redirfilter><usbdev product="  "></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("padded blank product was not marked")
	}
	for _, value := range []string{"gg", "0x", "0x12345", "12345", "0x0b10g", "0x-1", "-1.0", "yes"} {
		if !redirfiltersWithoutProduct(`<domain><devices><redirfilter><usbdev product="` + value + `"></usbdev></redirfilter></devices></domain>`) {
			t.Fatalf("invalid product %q was not marked", value)
		}
	}
	for _, value := range []string{"-1", "0", "a", "FFFF", "0x9", "0Xabcd", " 0x0B "} {
		if redirfiltersWithoutProduct(`<domain><devices><redirfilter><usbdev product="` + value + `"></usbdev></redirfilter></devices></domain>`) {
			t.Fatalf("known product %q was marked", value)
		}
	}
	if !redirfiltersWithoutProduct(`<domain><devices><redirfilter><usbdev product="1234"></usbdev><usbdev product="hub"></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("a second rule with an invalid product was not marked")
	}
	if redirfiltersWithoutProduct(`<domain><devices><redirdev type="spicevmc"></redirdev><hostdev><usbdev product="other"></usbdev></hostdev></devices></domain>`) {
		t.Fatal("redirection device or host device was marked as a filter")
	}
	if redirfiltersWithoutProduct("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if redirfiltersWithoutProduct("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingRedirfilterProduct(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirfilterProduct": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirfilterproduct", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向过滤产品", "product", "0x", "-1", "不改设备", "data-tip", "没有写明 USB 重定向过滤厂商"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirfilterproduct", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "过滤产品已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
