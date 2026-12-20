package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidFirmwareFeatureEnabled(t *testing.T) {
	if invalidFirmwareFeatureEnabled(`<domain><os><firmware><feature enabled="yes" name="secure-boot"/></firmware></os></domain>`) {
		t.Fatal("enabled yes")
	}
	if invalidFirmwareFeatureEnabled(`<domain><os><firmware><feature enabled=" NO " name="enrolled-keys"/></firmware></os></domain>`) {
		t.Fatal("trimmed no")
	}
	if invalidFirmwareFeatureEnabled(`<domain><os><firmware><feature enabled="Yes"/></firmware></os></domain>`) {
		t.Fatal("mixed case yes")
	}
	if !invalidFirmwareFeatureEnabled(`<domain><os><firmware><feature enabled=""/></firmware></os></domain>`) {
		t.Fatal("empty enabled")
	}
	if !invalidFirmwareFeatureEnabled(`<domain><os><firmware><feature enabled="maybe" name="secure-boot"/></firmware></os></domain>`) {
		t.Fatal("unknown enabled")
	}
	if !invalidFirmwareFeatureEnabled(`<domain><os><firmware><feature enabled=" yes no "/></firmware></os></domain>`) {
		t.Fatal("combined value")
	}
	if invalidFirmwareFeatureEnabled(`<domain><os><firmware><feature name="secure-boot"/></firmware></os></domain>`) {
		t.Fatal("missing enabled attribute")
	}
	if invalidFirmwareFeatureEnabled(`<domain><os><firmware></firmware></os></domain>`) {
		t.Fatal("omitted feature")
	}
	if invalidFirmwareFeatureEnabled(`<domain><os firmware="efi"></os></domain>`) {
		t.Fatal("firmware attribute is not a feature")
	}
	if invalidFirmwareFeatureEnabled(`<domain><os><loader secure="yes"/></os></domain>`) {
		t.Fatal("loader secure is not a firmware feature")
	}
	if invalidFirmwareFeatureEnabled(`<domain><launchSecurity type="tdx"><quoteGenerationService path="relative"/></launchSecurity></domain>`) {
		t.Fatal("quote generation path is not a firmware feature")
	}
	if invalidFirmwareFeatureEnabled(`<domain><devices><firmware><feature enabled=""/></firmware></devices></domain>`) {
		t.Fatal("feature outside os")
	}
	if invalidFirmwareFeatureEnabled(`<domain><os><bootmenu><feature enabled=""/></bootmenu></os></domain>`) {
		t.Fatal("feature outside firmware")
	}
	if invalidFirmwareFeatureEnabled(`<domain></domain>`) {
		t.Fatal("no os")
	}
	if invalidFirmwareFeatureEnabled(`<domain><os><firmware><feature enabled="yes"/></firmware></os>`) {
		t.Fatal("unreadable xml")
	}
	if invalidFirmwareFeatureEnabled("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidFirmwareFeatureEnabled(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidFirmwareFeatureEnabled": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidfirmwarefeatureenabled", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明固件功能开关", "feature", "不显示开关", "不改固件", "data-tip", "没有写明启动安全引用生成路径"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, `enabled="maybe"`) || strings.Contains(body, ">maybe<") || strings.Contains(body, "secure-boot") {
		t.Fatal("notice showed a firmware feature switch as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidfirmwarefeatureenabled", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 enabled") && strings.Contains(rendered.String(), "但仍没有可用功能开关") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 feature 元素、没有 enabled 属性，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
