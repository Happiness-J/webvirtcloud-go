package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityQuoteGenerationPath(t *testing.T) {
	if invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="tdx"><quoteGenerationService path="/var/run/tdx-qgs"/></launchSecurity></domain>`) {
		t.Fatal("absolute slash path")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type=" TDX "><quoteGenerationService path="  /var/run/tdx-qgs  "/></launchSecurity></domain>`) {
		t.Fatal("trimmed absolute path")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="tdx"><quoteGenerationService path="C:\qgs\socket"/></launchSecurity></domain>`) {
		t.Fatal("windows drive path")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="tdx"><quoteGenerationService path="d:/qgs/socket"/></launchSecurity></domain>`) {
		t.Fatal("drive with slash")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="tdx"><quoteGenerationService path="\\server\qgs"/></launchSecurity></domain>`) {
		t.Fatal("unc path")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="tdx"></launchSecurity></domain>`) {
		t.Fatal("omitted quote generation service")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="tdx"><quoteGenerationService/></launchSecurity></domain>`) {
		t.Fatal("missing path attribute")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="sev"><quoteGenerationService path=""/></launchSecurity></domain>`) {
		t.Fatal("sev type")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="sev-snp"><quoteGenerationService path="relative"/></launchSecurity></domain>`) {
		t.Fatal("sev-snp type")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="s390-pv"><quoteGenerationService path=""/></launchSecurity></domain>`) {
		t.Fatal("s390 type")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity><quoteGenerationService path=""/></launchSecurity></domain>`) {
		t.Fatal("missing type")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="tdx"><mrOwnerConfig></mrOwnerConfig></launchSecurity></domain>`) {
		t.Fatal("owner config is not quote generation path")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="tdx"><mrOwnerConfig>owner-config</mrOwnerConfig></launchSecurity></domain>`) {
		t.Fatal("filled owner config")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<domain></domain>`) {
		t.Fatal("no launch security")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("blank type")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("unrelated element")
	}
	if !invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="tdx"><quoteGenerationService path=""/></launchSecurity></domain>`) {
		t.Fatal("empty path")
	}
	if !invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="tdx"><quoteGenerationService path="  "/></launchSecurity></domain>`) {
		t.Fatal("blank path")
	}
	if !invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="tdx"><quoteGenerationService path="qgs.sock"/></launchSecurity></domain>`) {
		t.Fatal("relative path")
	}
	if !invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="tdx"><quoteGenerationService path="C:qgs"/></launchSecurity></domain>`) {
		t.Fatal("drive without separator")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<quoteGenerationService path=""/><domain><launchSecurity type="tdx"><quoteGenerationService path="/var/run/tdx-qgs"/></launchSecurity></domain>`) {
		t.Fatal("service outside domain")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<domain><devices><launchSecurity type="tdx"><quoteGenerationService path=""/></launchSecurity></devices></domain>`) {
		t.Fatal("nested launch security")
	}
	if !invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="tdx"><quoteGenerationService path="" socket="/tmp/qgs"/></launchSecurity></domain>`) {
		t.Fatal("empty path with another attribute")
	}
	if invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="tdx"><quoteGenerationService path="/var/run/tdx-qgs"><note/></quoteGenerationService></launchSecurity></domain>`) {
		t.Fatal("absolute path with child")
	}
	if !invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="tdx"><quoteGenerationService path="relative"/></launchSecurity><launchSecurity type="tdx"><quoteGenerationService path="/var/run/tdx-qgs"/></launchSecurity></domain>`) {
		t.Fatal("earlier relative path")
	}
	if !invalidLaunchSecurityQuoteGenerationPath(`<domain><launchSecurity type="tdx"><quoteGenerationService path="/var/run/tdx-qgs"/></launchSecurity><launchSecurity type="tdx"><quoteGenerationService path="relative"/></launchSecurity></domain>`) {
		t.Fatal("later relative path")
	}
	if invalidLaunchSecurityQuoteGenerationPath("<not") {
		t.Fatal("unreadable xml")
	}
	if invalidLaunchSecurityQuoteGenerationPath("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityQuoteGenerationPath(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityQuoteGenerationPath": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityquotegenerationpath", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全引用生成路径", "quoteGenerationService", "不显示路径", "不改启动安全", "data-tip", "没有写明启动安全所有者配置"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "path=/var/run") || strings.Contains(body, ">/var/run/tdx-qgs<") {
		t.Fatal("notice showed a quote generation path as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityquotegenerationpath", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 quoteGenerationService") && strings.Contains(rendered.String(), "但仍没有可用引用生成路径") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 quoteGenerationService 元素、没有 path 属性、类型不是 tdx，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
