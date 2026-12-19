package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityMRConfigID(t *testing.T) {
	if invalidLaunchSecurityMRConfigID(`<domain><launchSecurity type="tdx"><mrConfigId>cfg</mrConfigId></launchSecurity></domain>`) {
		t.Fatal("tdx config id")
	}
	if invalidLaunchSecurityMRConfigID(`<domain><launchSecurity type=" TDX "><mrConfigId>  cfg  </mrConfigId></launchSecurity></domain>`) {
		t.Fatal("trimmed tdx")
	}
	if invalidLaunchSecurityMRConfigID(`<domain><launchSecurity type="tdx"></launchSecurity></domain>`) {
		t.Fatal("omitted mrConfigId")
	}
	if invalidLaunchSecurityMRConfigID(`<domain><launchSecurity type="sev"><mrConfigId></mrConfigId></launchSecurity></domain>`) {
		t.Fatal("sev is not tdx")
	}
	if invalidLaunchSecurityMRConfigID(`<domain><launchSecurity type="sev-snp"><mrConfigId></mrConfigId></launchSecurity></domain>`) {
		t.Fatal("sev-snp is not tdx")
	}
	if invalidLaunchSecurityMRConfigID(`<domain><launchSecurity type="s390-pv"><mrConfigId></mrConfigId></launchSecurity></domain>`) {
		t.Fatal("s390-pv")
	}
	if invalidLaunchSecurityMRConfigID(`<domain><launchSecurity><mrConfigId></mrConfigId></launchSecurity></domain>`) {
		t.Fatal("omitted type")
	}
	if invalidLaunchSecurityMRConfigID(`<domain><launchSecurity type="tdx"><policy></policy></launchSecurity></domain>`) {
		t.Fatal("policy is not mrConfigId")
	}
	if invalidLaunchSecurityMRConfigID(`<domain><launchSecurity type="tdx"><policy>maybe</policy></launchSecurity></domain>`) {
		t.Fatal("invalid policy is not a missing config id")
	}
	if invalidLaunchSecurityMRConfigID(`<domain><launchSecurity type="sev-es"><mrConfigId></mrConfigId></launchSecurity></domain>`) {
		t.Fatal("unknown type")
	}
	if invalidLaunchSecurityMRConfigID(`<domain></domain>`) {
		t.Fatal("omitted launch security")
	}
	if invalidLaunchSecurityMRConfigID(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("empty type is not a configuration id")
	}
	if invalidLaunchSecurityMRConfigID(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("performance event")
	}
	if !invalidLaunchSecurityMRConfigID(`<domain><launchSecurity type="tdx"><mrConfigId></mrConfigId></launchSecurity></domain>`) {
		t.Fatal("empty mrConfigId")
	}
	if !invalidLaunchSecurityMRConfigID(`<domain><launchSecurity type="tdx"><mrConfigId>  </mrConfigId></launchSecurity></domain>`) {
		t.Fatal("blank mrConfigId")
	}
	if invalidLaunchSecurityMRConfigID(`<launchSecurity type="tdx"><mrConfigId></mrConfigId></launchSecurity><domain><launchSecurity type="tdx"><mrConfigId>cfg</mrConfigId></launchSecurity></domain>`) {
		t.Fatal("launch security outside domain")
	}
	if invalidLaunchSecurityMRConfigID(`<domain><devices><launchSecurity type="tdx"><mrConfigId></mrConfigId></launchSecurity></devices></domain>`) {
		t.Fatal("launch security not a direct child")
	}
	if !invalidLaunchSecurityMRConfigID(`<domain><launchSecurity type="tdx"><mrConfigId type=""></mrConfigId></launchSecurity></domain>`) {
		t.Fatal("empty nested element is not config id text")
	}
	if invalidLaunchSecurityMRConfigID(`<domain><launchSecurity type="tdx"><mrConfigId>cfg<note/></mrConfigId></launchSecurity></domain>`) {
		t.Fatal("nested note keeps a valid config id")
	}
	if invalidLaunchSecurityMRConfigID(`<domain><launchSecurity type="tdx"><mrConfigId>cfg</mrConfigId></launchSecurity><launchSecurity type="tdx"><mrConfigId>other</mrConfigId></launchSecurity></domain>`) {
		t.Fatal("later valid config id")
	}
	if !invalidLaunchSecurityMRConfigID(`<domain><launchSecurity type="tdx"><mrConfigId>cfg</mrConfigId></launchSecurity><launchSecurity type="tdx"><mrConfigId></mrConfigId></launchSecurity></domain>`) {
		t.Fatal("later empty config id")
	}
	if invalidLaunchSecurityMRConfigID("<not") {
		t.Fatal("unreadable xml")
	}
	if invalidLaunchSecurityMRConfigID("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityMRConfigID(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityMRConfigID": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritymrconfigid", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全配置标识", "mrConfigId", "不显示配置标识", "不改启动安全", "data-tip", "没有写明启动安全信任域策略"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "mrConfigId=cfg") || strings.Contains(body, ">cfg<") {
		t.Fatal("notice showed a launch security configuration id as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritymrconfigid", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 mrConfigId") && strings.Contains(rendered.String(), "但仍没有可用配置标识") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 mrConfigId 元素、类型不是 tdx，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
