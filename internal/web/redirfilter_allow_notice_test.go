package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirfiltersWithoutAllow(t *testing.T) {
	if redirfiltersWithoutAllow(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a redirection filter was marked")
	}
	if redirfiltersWithoutAllow(`<domain><devices><redirfilter></redirfilter></devices></domain>`) {
		t.Fatal("filter without a usbdev rule was marked")
	}
	if !redirfiltersWithoutAllow(`<domain><devices><redirfilter><usbdev></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("usbdev without allow was not marked")
	}
	if !redirfiltersWithoutAllow(`<domain><devices><redirfilter><usbdev allow=""></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("blank allow was not marked")
	}
	if !redirfiltersWithoutAllow(`<domain><devices><redirfilter><usbdev allow="  "></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("padded blank allow was not marked")
	}
	if !redirfiltersWithoutAllow(`<domain><devices><redirfilter><usbdev allow="maybe"></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("unknown allow was not marked")
	}
	for _, value := range []string{"yes", "no", " YES "} {
		if redirfiltersWithoutAllow(`<domain><devices><redirfilter><usbdev allow="` + value + `"></usbdev></redirfilter></devices></domain>`) {
			t.Fatalf("known allow %q was marked", value)
		}
	}
	if !redirfiltersWithoutAllow(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev><usbdev allow="other"></usbdev></redirfilter></devices></domain>`) {
		t.Fatal("a second rule with an invalid allow was not marked")
	}
	if redirfiltersWithoutAllow(`<domain><devices><redirdev type="spicevmc" startupPolicy="other"></redirdev><hostdev><usbdev allow="other"></usbdev></hostdev></devices></domain>`) {
		t.Fatal("redirection device or host device was marked as a filter")
	}
	if redirfiltersWithoutAllow("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if redirfiltersWithoutAllow("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingRedirfilterAllow(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirfilterAllow": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirfilterallow", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向过滤动作", "allow", "yes", "no", "不改设备", "data-tip", "没有写明重定向启动策略"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirfilterallow", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "过滤动作已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
