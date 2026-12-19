package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityMROwnerConfig(t *testing.T) {
	if invalidLaunchSecurityMROwnerConfig(`<domain><launchSecurity type="tdx"><mrOwnerConfig>owner-config</mrOwnerConfig></launchSecurity></domain>`) {
		t.Fatal("tdx owner config")
	}
	if invalidLaunchSecurityMROwnerConfig(`<domain><launchSecurity type=" TDX "><mrOwnerConfig>  owner-config  </mrOwnerConfig></launchSecurity></domain>`) {
		t.Fatal("trimmed tdx")
	}
	if invalidLaunchSecurityMROwnerConfig(`<domain><launchSecurity type="tdx"></launchSecurity></domain>`) {
		t.Fatal("omitted mrOwnerConfig")
	}
	if invalidLaunchSecurityMROwnerConfig(`<domain><launchSecurity type="sev"><mrOwnerConfig></mrOwnerConfig></launchSecurity></domain>`) {
		t.Fatal("sev is not tdx")
	}
	if invalidLaunchSecurityMROwnerConfig(`<domain><launchSecurity type="sev-snp"><mrOwnerConfig></mrOwnerConfig></launchSecurity></domain>`) {
		t.Fatal("sev-snp is not tdx")
	}
	if invalidLaunchSecurityMROwnerConfig(`<domain><launchSecurity type="s390-pv"><mrOwnerConfig></mrOwnerConfig></launchSecurity></domain>`) {
		t.Fatal("s390-pv")
	}
	if invalidLaunchSecurityMROwnerConfig(`<domain><launchSecurity><mrOwnerConfig></mrOwnerConfig></launchSecurity></domain>`) {
		t.Fatal("omitted type")
	}
	if invalidLaunchSecurityMROwnerConfig(`<domain><launchSecurity type="tdx"><mrOwner></mrOwner></launchSecurity></domain>`) {
		t.Fatal("mrOwner is not mrOwnerConfig")
	}
	if invalidLaunchSecurityMROwnerConfig(`<domain><launchSecurity type="tdx"><mrOwner>owner</mrOwner></launchSecurity></domain>`) {
		t.Fatal("valid owner is not a missing owner config")
	}
	if invalidLaunchSecurityMROwnerConfig(`<domain><launchSecurity type="sev-es"><mrOwnerConfig></mrOwnerConfig></launchSecurity></domain>`) {
		t.Fatal("unknown type")
	}
	if invalidLaunchSecurityMROwnerConfig(`<domain></domain>`) {
		t.Fatal("omitted launch security")
	}
	if invalidLaunchSecurityMROwnerConfig(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("empty type is not a owner config")
	}
	if invalidLaunchSecurityMROwnerConfig(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("performance event")
	}
	if !invalidLaunchSecurityMROwnerConfig(`<domain><launchSecurity type="tdx"><mrOwnerConfig></mrOwnerConfig></launchSecurity></domain>`) {
		t.Fatal("empty mrOwnerConfig")
	}
	if !invalidLaunchSecurityMROwnerConfig(`<domain><launchSecurity type="tdx"><mrOwnerConfig>  </mrOwnerConfig></launchSecurity></domain>`) {
		t.Fatal("blank mrOwnerConfig")
	}
	if invalidLaunchSecurityMROwnerConfig(`<launchSecurity type="tdx"><mrOwnerConfig></mrOwnerConfig></launchSecurity><domain><launchSecurity type="tdx"><mrOwnerConfig>owner-config</mrOwnerConfig></launchSecurity></domain>`) {
		t.Fatal("launch security outside domain")
	}
	if invalidLaunchSecurityMROwnerConfig(`<domain><devices><launchSecurity type="tdx"><mrOwnerConfig></mrOwnerConfig></launchSecurity></devices></domain>`) {
		t.Fatal("launch security not a direct child")
	}
	if !invalidLaunchSecurityMROwnerConfig(`<domain><launchSecurity type="tdx"><mrOwnerConfig type=""></mrOwnerConfig></launchSecurity></domain>`) {
		t.Fatal("empty nested element is not owner config text")
	}
	if invalidLaunchSecurityMROwnerConfig(`<domain><launchSecurity type="tdx"><mrOwnerConfig>owner-config<note/></mrOwnerConfig></launchSecurity></domain>`) {
		t.Fatal("nested note keeps a valid owner config")
	}
	if invalidLaunchSecurityMROwnerConfig(`<domain><launchSecurity type="tdx"><mrOwnerConfig>owner-config</mrOwnerConfig></launchSecurity><launchSecurity type="tdx"><mrOwnerConfig>other</mrOwnerConfig></launchSecurity></domain>`) {
		t.Fatal("later valid owner config")
	}
	if !invalidLaunchSecurityMROwnerConfig(`<domain><launchSecurity type="tdx"><mrOwnerConfig>owner-config</mrOwnerConfig></launchSecurity><launchSecurity type="tdx"><mrOwnerConfig></mrOwnerConfig></launchSecurity></domain>`) {
		t.Fatal("later empty owner config")
	}
	if invalidLaunchSecurityMROwnerConfig("<not") {
		t.Fatal("unreadable xml")
	}
	if invalidLaunchSecurityMROwnerConfig("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityMROwnerConfig(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityMROwnerConfig": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritymrownerconfig", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全所有者配置", "mrOwnerConfig", "不显示所有者配置", "不改启动安全", "data-tip", "没有写明启动安全所有者"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "mrOwnerConfig=owner-config") || strings.Contains(body, ">owner-config<") {
		t.Fatal("notice showed a launch security owner config as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritymrownerconfig", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 mrOwnerConfig") && strings.Contains(rendered.String(), "但仍没有可用所有者配置") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 mrOwnerConfig 元素、类型不是 tdx，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
