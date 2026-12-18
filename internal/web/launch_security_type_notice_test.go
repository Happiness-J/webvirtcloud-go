package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityType(t *testing.T) {
	if invalidLaunchSecurityType(`<domain><launchSecurity type="sev"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("sev")
	}
	if invalidLaunchSecurityType(`<domain><launchSecurity type=" SEV-SNP "></launchSecurity></domain>`) {
		t.Fatal("trimmed sev-snp")
	}
	for _, name := range []string{"s390-pv", "tdx"} {
		if invalidLaunchSecurityType(`<domain><launchSecurity type="` + name + `"></launchSecurity></domain>`) {
			t.Fatal(name)
		}
	}
	if invalidLaunchSecurityType(`<domain><launchSecurity><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("omitted type")
	}
	if invalidLaunchSecurityType(`<domain><launchSecurity type="sev"><cbitpos type=""/></launchSecurity></domain>`) {
		t.Fatal("nested type")
	}
	if invalidLaunchSecurityType(`<domain></domain>`) {
		t.Fatal("omitted launch security")
	}
	if invalidLaunchSecurityType(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("event name is not a launch security type")
	}
	if !invalidLaunchSecurityType(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("empty type")
	}
	if !invalidLaunchSecurityType(`<domain><launchSecurity type="  "></launchSecurity></domain>`) {
		t.Fatal("blank type")
	}
	if !invalidLaunchSecurityType(`<domain><launchSecurity type="sev-es"></launchSecurity></domain>`) {
		t.Fatal("unknown type")
	}
	if !invalidLaunchSecurityType(`<domain><launchSecurity type="sev tdx"></launchSecurity></domain>`) {
		t.Fatal("combined type")
	}
	if !invalidLaunchSecurityType(`<domain><launchSecurity type="cmt"></launchSecurity></domain>`) {
		t.Fatal("event name is not a launch security type")
	}
	if invalidLaunchSecurityType(`<launchSecurity type=""></launchSecurity><domain><launchSecurity type="tdx"></launchSecurity></domain>`) {
		t.Fatal("launch security outside domain")
	}
	if invalidLaunchSecurityType(`<domain><devices><launchSecurity type=""></launchSecurity></devices></domain>`) {
		t.Fatal("launch security not a direct child")
	}
	if invalidLaunchSecurityType("<not") {
		t.Fatal("unreadable xml")
	}
	if invalidLaunchSecurityType("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritytype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全类型", "launchSecurity", "不显示类型", "不改启动安全", "data-tip", "没有写明性能事件"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "type=sev") || strings.Contains(body, "type=tdx") {
		t.Fatal("notice showed a launch security type as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritytype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 type") && strings.Contains(rendered.String(), "但仍没有可用类型") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 type 属性，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
