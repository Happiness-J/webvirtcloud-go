package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityMROwner(t *testing.T) {
	if invalidLaunchSecurityMROwner(`<domain><launchSecurity type="tdx"><mrOwner>owner</mrOwner></launchSecurity></domain>`) {
		t.Fatal("tdx owner")
	}
	if invalidLaunchSecurityMROwner(`<domain><launchSecurity type=" TDX "><mrOwner>  owner  </mrOwner></launchSecurity></domain>`) {
		t.Fatal("trimmed tdx")
	}
	if invalidLaunchSecurityMROwner(`<domain><launchSecurity type="tdx"></launchSecurity></domain>`) {
		t.Fatal("omitted mrOwner")
	}
	if invalidLaunchSecurityMROwner(`<domain><launchSecurity type="sev"><mrOwner></mrOwner></launchSecurity></domain>`) {
		t.Fatal("sev is not tdx")
	}
	if invalidLaunchSecurityMROwner(`<domain><launchSecurity type="sev-snp"><mrOwner></mrOwner></launchSecurity></domain>`) {
		t.Fatal("sev-snp is not tdx")
	}
	if invalidLaunchSecurityMROwner(`<domain><launchSecurity type="s390-pv"><mrOwner></mrOwner></launchSecurity></domain>`) {
		t.Fatal("s390-pv")
	}
	if invalidLaunchSecurityMROwner(`<domain><launchSecurity><mrOwner></mrOwner></launchSecurity></domain>`) {
		t.Fatal("omitted type")
	}
	if invalidLaunchSecurityMROwner(`<domain><launchSecurity type="tdx"><policy></policy></launchSecurity></domain>`) {
		t.Fatal("policy is not mrOwner")
	}
	if invalidLaunchSecurityMROwner(`<domain><launchSecurity type="tdx"><policy>maybe</policy></launchSecurity></domain>`) {
		t.Fatal("invalid policy is not a missing owner")
	}
	if invalidLaunchSecurityMROwner(`<domain><launchSecurity type="sev-es"><mrOwner></mrOwner></launchSecurity></domain>`) {
		t.Fatal("unknown type")
	}
	if invalidLaunchSecurityMROwner(`<domain></domain>`) {
		t.Fatal("omitted launch security")
	}
	if invalidLaunchSecurityMROwner(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("empty type is not a owner")
	}
	if invalidLaunchSecurityMROwner(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("performance event")
	}
	if !invalidLaunchSecurityMROwner(`<domain><launchSecurity type="tdx"><mrOwner></mrOwner></launchSecurity></domain>`) {
		t.Fatal("empty mrOwner")
	}
	if !invalidLaunchSecurityMROwner(`<domain><launchSecurity type="tdx"><mrOwner>  </mrOwner></launchSecurity></domain>`) {
		t.Fatal("blank mrOwner")
	}
	if invalidLaunchSecurityMROwner(`<launchSecurity type="tdx"><mrOwner></mrOwner></launchSecurity><domain><launchSecurity type="tdx"><mrOwner>owner</mrOwner></launchSecurity></domain>`) {
		t.Fatal("launch security outside domain")
	}
	if invalidLaunchSecurityMROwner(`<domain><devices><launchSecurity type="tdx"><mrOwner></mrOwner></launchSecurity></devices></domain>`) {
		t.Fatal("launch security not a direct child")
	}
	if !invalidLaunchSecurityMROwner(`<domain><launchSecurity type="tdx"><mrOwner type=""></mrOwner></launchSecurity></domain>`) {
		t.Fatal("empty nested element is not owner text")
	}
	if invalidLaunchSecurityMROwner(`<domain><launchSecurity type="tdx"><mrOwner>owner<note/></mrOwner></launchSecurity></domain>`) {
		t.Fatal("nested note keeps a valid owner")
	}
	if invalidLaunchSecurityMROwner(`<domain><launchSecurity type="tdx"><mrOwner>owner</mrOwner></launchSecurity><launchSecurity type="tdx"><mrOwner>other</mrOwner></launchSecurity></domain>`) {
		t.Fatal("later valid owner")
	}
	if !invalidLaunchSecurityMROwner(`<domain><launchSecurity type="tdx"><mrOwner>owner</mrOwner></launchSecurity><launchSecurity type="tdx"><mrOwner></mrOwner></launchSecurity></domain>`) {
		t.Fatal("later empty owner")
	}
	if invalidLaunchSecurityMROwner("<not") {
		t.Fatal("unreadable xml")
	}
	if invalidLaunchSecurityMROwner("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityMROwner(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityMROwner": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritymrowner", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全所有者", "mrOwner", "不显示所有者", "不改启动安全", "data-tip", "没有写明启动安全配置标识"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "mrOwner=owner") || strings.Contains(body, ">owner<") {
		t.Fatal("notice showed a launch security owner as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritymrowner", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 mrOwner") && strings.Contains(rendered.String(), "但仍没有可用所有者") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 mrOwner 元素、类型不是 tdx，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
