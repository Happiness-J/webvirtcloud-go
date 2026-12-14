package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirfiltersWithoutClass(t *testing.T) {
	if redirfiltersWithoutClass(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a redirection filter was marked")
	}
	if redirfiltersWithoutClass(`<domain><devices><redirfilter></redirfilter></devices></domain>`) {
		t.Fatal("filter without a usbdev rule was marked")
	}
	if redirfiltersWithoutClass(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("usbdev without class was marked")
	}
	if !redirfiltersWithoutClass(`<domain><devices><redirfilter><usbdev class=""></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("blank class was not marked")
	}
	if !redirfiltersWithoutClass(`<domain><devices><redirfilter><usbdev class="  "></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("padded blank class was not marked")
	}
	for _, value := range []string{"gg", "0x", "0x123", "123", "0b10", "0x-1", "-1.0", "yes"} {
		if !redirfiltersWithoutClass(`<domain><devices><redirfilter><usbdev class="` + value + `"></usbdev></redirfilter></devices></domain>`) {
			t.Fatalf("invalid class %q was not marked", value)
		}
	}
	for _, value := range []string{"-1", "0", "a", "FF", "0x9", "0Xab", " 0x0B "} {
		if redirfiltersWithoutClass(`<domain><devices><redirfilter><usbdev class="` + value + `"></usbdev></redirfilter></devices></domain>`) {
			t.Fatalf("known class %q was marked", value)
		}
	}
	if !redirfiltersWithoutClass(`<domain><devices><redirfilter><usbdev class="09"></usbdev><usbdev class="hub"></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("a second rule with an invalid class was not marked")
	}
	if redirfiltersWithoutClass(`<domain><devices><redirdev type="spicevmc"></redirdev><hostdev><usbdev class="other"></usbdev></hostdev></devices></domain>`) {
		t.Fatal("redirection device or host device was marked as a filter")
	}
	if redirfiltersWithoutClass("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if redirfiltersWithoutClass("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingRedirfilterClass(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirfilterClass": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirfilterclass", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向过滤类别", "class", "0x", "-1", "不改设备", "data-tip", "没有写明 USB 重定向过滤动作"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirfilterclass", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "过滤类别已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
