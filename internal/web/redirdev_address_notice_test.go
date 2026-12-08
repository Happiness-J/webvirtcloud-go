package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithoutAddress(t *testing.T) {
	if redirdevsWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	missing := redirdevsWithoutAddress(`<domain><devices><redirdev type="spicevmc" bus="usb"></redirdev></devices></domain>`)
	if len(missing) != 1 || missing[0].Label != "spicevmc · usb" {
		t.Fatalf("redirdev without an address type was not marked: %#v", missing)
	}
	blank := redirdevsWithoutAddress(`<domain><devices><redirdev type="tcp" bus="usb"><address type="  "></address></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "tcp · usb" {
		t.Fatal("blank address type was not marked")
	}
	unnamed := redirdevsWithoutAddress(`<domain><devices><redirdev></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type or address was not marked")
	}
	if redirdevsWithoutAddress(`<domain><devices><redirdev type="unix" bus="usb"><address type="usb"></address></redirdev></devices></domain>`) != nil {
		t.Fatal("redirdev with an address type was marked")
	}
	mixed := redirdevsWithoutAddress(`<domain><devices><redirdev type="spicevmc" bus="usb"><address type="usb"></address></redirdev><redirdev type="tcp"></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "tcp" {
		t.Fatal("one unset address among addressed devices was not marked")
	}
	if redirdevsWithoutAddress(`<domain><devices><input type="tablet" bus="usb"></input></devices></domain>`) != nil {
		t.Fatal("input device was marked as a redirection device")
	}
	if redirdevsWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevAddresses": []missingRedirdevAddress{{Label: "spicevmc · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向地址", "address type", "不改设备", "data-tip", "没有写明 USB 重定向类型", "spicevmc · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 USB 重定向设备没有填写 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
