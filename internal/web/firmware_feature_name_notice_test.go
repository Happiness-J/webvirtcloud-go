package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidFirmwareFeatureName(t *testing.T) {
	if invalidFirmwareFeatureName(`<domain><os><firmware><feature enabled="yes" name="secure-boot"/></firmware></os></domain>`) {
		t.Fatal("secure-boot")
	}
	if invalidFirmwareFeatureName(`<domain><os><firmware><feature name=" enrolled-keys " enabled="no"/></firmware></os></domain>`) {
		t.Fatal("trimmed enrolled-keys")
	}
	if invalidFirmwareFeatureName(`<domain><os><firmware><feature name="Secure-Boot"/></firmware></os></domain>`) {
		t.Fatal("mixed case secure-boot")
	}
	if !invalidFirmwareFeatureName(`<domain><os><firmware><feature name=""/></firmware></os></domain>`) {
		t.Fatal("empty name")
	}
	if !invalidFirmwareFeatureName(`<domain><os><firmware><feature name="smm" enabled="yes"/></firmware></os></domain>`) {
		t.Fatal("unknown name")
	}
	if !invalidFirmwareFeatureName(`<domain><os><firmware><feature name=" secure-boot enrolled-keys "/></firmware></os></domain>`) {
		t.Fatal("combined value")
	}
	if invalidFirmwareFeatureName(`<domain><os><firmware><feature enabled="yes"/></firmware></os></domain>`) {
		t.Fatal("missing name attribute")
	}
	if invalidFirmwareFeatureName(`<domain><os><firmware></firmware></os></domain>`) {
		t.Fatal("omitted feature")
	}
	if invalidFirmwareFeatureName(`<domain><os firmware="efi"></os></domain>`) {
		t.Fatal("firmware attribute is not a feature name")
	}
	if invalidFirmwareFeatureName(`<domain><os><loader secure="yes"/></os></domain>`) {
		t.Fatal("loader secure is not a firmware feature name")
	}
	if invalidFirmwareFeatureName(`<domain><launchSecurity type="tdx"><quoteGenerationService path="relative"/></launchSecurity></domain>`) {
		t.Fatal("quote generation path is not a firmware feature name")
	}
	if invalidFirmwareFeatureName(`<domain><devices><firmware><feature name="smm"/></firmware></devices></domain>`) {
		t.Fatal("feature outside os")
	}
	if invalidFirmwareFeatureName(`<domain><os><bootmenu><feature name="smm"/></bootmenu></os></domain>`) {
		t.Fatal("feature outside firmware")
	}
	if invalidFirmwareFeatureName(`<domain></domain>`) {
		t.Fatal("no os")
	}
	if invalidFirmwareFeatureName(`<domain><os><firmware><feature name="secure-boot"/></firmware></os>`) {
		t.Fatal("unreadable xml")
	}
	if invalidFirmwareFeatureName("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidFirmwareFeatureName(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidFirmwareFeatureName": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidfirmwarefeaturename", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明固件功能名称", "feature", "不显示名称", "不改固件", "data-tip", "没有写明固件功能开关"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, `name="smm"`) || strings.Contains(body, ">smm<") {
		t.Fatal("notice showed a firmware feature name as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidfirmwarefeaturename", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 name") && strings.Contains(rendered.String(), "但仍没有可用功能名称") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 feature 元素、没有 name 属性，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
