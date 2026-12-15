package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithoutAlias(t *testing.T) {
	if redirdevsWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	missing := redirdevsWithoutAlias(`<domain><devices><redirdev type="spicevmc" bus="usb"></redirdev></devices></domain>`)
	if len(missing) != 1 || missing[0].Label != "spicevmc · usb" {
		t.Fatalf("redirdev without an alias was not marked: %+v", missing)
	}
	blank := redirdevsWithoutAlias(`<domain><devices><redirdev type="tcp"><alias name=""></alias></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "tcp" {
		t.Fatalf("blank alias was not marked: %+v", blank)
	}
	padded := redirdevsWithoutAlias(`<domain><devices><redirdev type="unix"><alias name=" redir "></alias></redirdev></devices></domain>`)
	if len(padded) != 1 || padded[0].Label != "unix" {
		t.Fatalf("padded alias was not marked: %+v", padded)
	}
	for _, value := range []string{"redir/1", "redir 1", "重定向", "ua-redir!", ""} {
		got := redirdevsWithoutAlias(`<domain><devices><redirdev type="spicevmc"><alias name="` + value + `"></alias></redirdev></devices></domain>`)
		if len(got) != 1 {
			t.Fatalf("invalid alias %q was not marked", value)
		}
	}
	for _, value := range []string{"redir", "ua-redir.1", "usb_redir-0", "A1"} {
		if redirdevsWithoutAlias(`<domain><devices><redirdev type="spicevmc" bus="usb"><alias name="`+value+`"></alias></redirdev></devices></domain>`) != nil {
			t.Fatalf("known alias %q was marked", value)
		}
	}
	unnamed := redirdevsWithoutAlias(`<domain><devices><redirdev></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type or alias was not marked")
	}
	mixed := redirdevsWithoutAlias(`<domain><devices><redirdev type="spicevmc"><alias name="ua-redir"></alias></redirdev><redirdev type="tcp" bus="usb"></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "tcp · usb" {
		t.Fatalf("one unset alias among named devices was not marked: %+v", mixed)
	}
	if redirdevsWithoutAlias(`<domain><devices><redirfilter><usbdev version="other"></usbdev></redirfilter><controller><alias></alias></controller></devices></domain>`) != nil {
		t.Fatal("filter rule or controller was marked as a redirection device")
	}
	if redirdevsWithoutAlias("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithoutAlias("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevAliases": []missingRedirdevAlias{{Label: "spicevmc · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevalias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向别名", "alias name", "不改设备", "data-tip", "没有写明 USB 重定向过滤版本", "spicevmc · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevalias", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "别名已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
