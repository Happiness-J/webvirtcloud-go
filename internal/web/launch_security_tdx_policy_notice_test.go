package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityTDXPolicy(t *testing.T) {
	if invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="tdx"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("tdx hex")
	}
	if invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type=" TDX "><policy> 0AbC </policy></launchSecurity></domain>`) {
		t.Fatal("trimmed tdx")
	}
	if invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="tdx"><policy>ff</policy></launchSecurity></domain>`) {
		t.Fatal("bare hex")
	}
	if invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="tdx"></launchSecurity></domain>`) {
		t.Fatal("omitted policy")
	}
	if invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="sev"><policy></policy></launchSecurity></domain>`) {
		t.Fatal("sev is not tdx")
	}
	if invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="sev-snp"><policy>maybe</policy></launchSecurity></domain>`) {
		t.Fatal("sev-snp is not tdx")
	}
	if invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="s390-pv"><policy></policy></launchSecurity></domain>`) {
		t.Fatal("s390-pv")
	}
	if invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity><policy></policy></launchSecurity></domain>`) {
		t.Fatal("omitted type")
	}
	if invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="tdx"><mrConfigId>cfg</mrConfigId></launchSecurity></domain>`) {
		t.Fatal("mrConfigId is not policy")
	}
	if invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="tdx" vcek="maybe"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("vcek is not policy")
	}
	if invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="sev-es"><policy></policy></launchSecurity></domain>`) {
		t.Fatal("unknown type")
	}
	if invalidLaunchSecurityTDXPolicy(`<domain></domain>`) {
		t.Fatal("omitted launch security")
	}
	if invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("empty type is not a trust domain policy")
	}
	if invalidLaunchSecurityTDXPolicy(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("performance event")
	}
	if !invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="tdx"><policy></policy></launchSecurity></domain>`) {
		t.Fatal("empty policy")
	}
	if !invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="tdx"><policy>  </policy></launchSecurity></domain>`) {
		t.Fatal("blank policy")
	}
	if !invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="tdx"><policy>0x</policy></launchSecurity></domain>`) {
		t.Fatal("bare prefix")
	}
	if !invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="tdx"><policy>0x1g</policy></launchSecurity></domain>`) {
		t.Fatal("non hex")
	}
	if !invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="tdx"><policy>+1</policy></launchSecurity></domain>`) {
		t.Fatal("signed")
	}
	if invalidLaunchSecurityTDXPolicy(`<launchSecurity type="tdx"><policy></policy></launchSecurity><domain><launchSecurity type="tdx"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("launch security outside domain")
	}
	if invalidLaunchSecurityTDXPolicy(`<domain><devices><launchSecurity type="tdx"><policy></policy></launchSecurity></devices></domain>`) {
		t.Fatal("launch security not a direct child")
	}
	if !invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="tdx"><policy type=""></policy></launchSecurity></domain>`) {
		t.Fatal("empty nested element is not policy text")
	}
	if invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="tdx"><policy>0x1<note/></policy></launchSecurity></domain>`) {
		t.Fatal("nested note keeps a valid policy")
	}
	if invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="tdx"><policy>0x1</policy></launchSecurity><launchSecurity type="tdx"><policy>ff</policy></launchSecurity></domain>`) {
		t.Fatal("later valid policy")
	}
	if !invalidLaunchSecurityTDXPolicy(`<domain><launchSecurity type="tdx"><policy>0x1</policy></launchSecurity><launchSecurity type="tdx"><policy>maybe</policy></launchSecurity></domain>`) {
		t.Fatal("later invalid policy")
	}
	if invalidLaunchSecurityTDXPolicy("<not") {
		t.Fatal("unreadable xml")
	}
	if invalidLaunchSecurityTDXPolicy("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityTDXPolicy(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityTDXPolicy": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritytdxpolicy", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全信任域策略", "policy", "不显示策略", "不改启动安全", "data-tip", "没有写明启动安全版本化芯片密钥"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "policy=0x") || strings.Contains(body, "0x1") {
		t.Fatal("notice showed a launch security trust domain policy as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritytdxpolicy", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 policy") && strings.Contains(rendered.String(), "但仍没有可用信任域策略") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 policy 元素、类型不是 tdx，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
