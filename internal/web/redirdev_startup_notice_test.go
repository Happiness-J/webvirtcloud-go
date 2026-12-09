package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithoutStartupPolicy(t *testing.T) {
	if redirdevsWithoutStartupPolicy(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithoutStartupPolicy(`<domain><devices><redirdev type="spicevmc" bus="usb"></redirdev></devices></domain>`) {
		t.Fatal("omitted startupPolicy was marked")
	}
	if !redirdevsWithoutStartupPolicy(`<domain><devices><redirdev type="spicevmc" startupPolicy=""></redirdev></devices></domain>`) {
		t.Fatal("blank startupPolicy was not marked")
	}
	if !redirdevsWithoutStartupPolicy(`<domain><devices><redirdev type="tcp" startupPolicy="  "></redirdev></devices></domain>`) {
		t.Fatal("padded blank startupPolicy was not marked")
	}
	if !redirdevsWithoutStartupPolicy(`<domain><devices><redirdev type="unix" startupPolicy="required"></redirdev></devices></domain>`) {
		t.Fatal("unknown startupPolicy was not marked")
	}
	for _, value := range []string{"mandatory", "requisite", "optional", " Optional "} {
		if redirdevsWithoutStartupPolicy(`<domain><devices><redirdev type="spicevmc" startupPolicy="` + value + `"></redirdev></devices></domain>`) {
			t.Fatalf("known startupPolicy %q was marked", value)
		}
	}
	if !redirdevsWithoutStartupPolicy(`<domain><devices><redirdev type="spicevmc" startupPolicy="mandatory"></redirdev><redirdev type="tcp" startupPolicy="other"></redirdev></devices></domain>`) {
		t.Fatal("a second device with an invalid startupPolicy was not marked")
	}
	if redirdevsWithoutStartupPolicy(`<domain><devices><hostdev type="usb" startupPolicy="other"></hostdev></devices></domain>`) {
		t.Fatal("host device was marked as redirection")
	}
	if redirdevsWithoutStartupPolicy("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if redirdevsWithoutStartupPolicy("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingRedirdevStartup(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevStartup": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevstartup", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明重定向启动策略", "startupPolicy", "mandatory", "optional", "不改设备", "data-tip", "没有写明 USB 重定向类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevstartup", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "启动策略已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
