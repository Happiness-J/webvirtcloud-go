package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityPolicy(t *testing.T) {
	if invalidLaunchSecurityPolicy(`<domain><launchSecurity type="sev"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("sev hex")
	}
	if invalidLaunchSecurityPolicy(`<domain><launchSecurity type=" SEV-SNP "><policy> 0AbC </policy></launchSecurity></domain>`) {
		t.Fatal("trimmed sev-snp")
	}
	if invalidLaunchSecurityPolicy(`<domain><launchSecurity type="sev"><policy>ff</policy></launchSecurity></domain>`) {
		t.Fatal("bare hex")
	}
	if invalidLaunchSecurityPolicy(`<domain><launchSecurity type="sev"></launchSecurity></domain>`) {
		t.Fatal("omitted policy")
	}
	if invalidLaunchSecurityPolicy(`<domain><launchSecurity type="s390-pv"><policy></policy></launchSecurity></domain>`) {
		t.Fatal("s390-pv")
	}
	if invalidLaunchSecurityPolicy(`<domain><launchSecurity type="tdx"><policy>maybe</policy></launchSecurity></domain>`) {
		t.Fatal("tdx")
	}
	if invalidLaunchSecurityPolicy(`<domain><launchSecurity><policy></policy></launchSecurity></domain>`) {
		t.Fatal("omitted type")
	}
	if invalidLaunchSecurityPolicy(`<domain><launchSecurity type="sev"><cbitpos>1</cbitpos></launchSecurity></domain>`) {
		t.Fatal("other child")
	}
	if invalidLaunchSecurityPolicy(`<domain><launchSecurity type="sev-es"><policy></policy></launchSecurity></domain>`) {
		t.Fatal("unknown type")
	}
	if invalidLaunchSecurityPolicy(`<domain></domain>`) {
		t.Fatal("omitted launch security")
	}
	if invalidLaunchSecurityPolicy(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("empty type is not a policy")
	}
	if invalidLaunchSecurityPolicy(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("performance event")
	}
	if !invalidLaunchSecurityPolicy(`<domain><launchSecurity type="sev"><policy></policy></launchSecurity></domain>`) {
		t.Fatal("empty policy")
	}
	if !invalidLaunchSecurityPolicy(`<domain><launchSecurity type="sev"><policy>  </policy></launchSecurity></domain>`) {
		t.Fatal("blank policy")
	}
	if !invalidLaunchSecurityPolicy(`<domain><launchSecurity type="sev-snp"><policy>0x</policy></launchSecurity></domain>`) {
		t.Fatal("bare prefix")
	}
	if !invalidLaunchSecurityPolicy(`<domain><launchSecurity type="sev"><policy>0x1g</policy></launchSecurity></domain>`) {
		t.Fatal("non hex")
	}
	if !invalidLaunchSecurityPolicy(`<domain><launchSecurity type="sev"><policy>+1</policy></launchSecurity></domain>`) {
		t.Fatal("signed")
	}
	if invalidLaunchSecurityPolicy(`<launchSecurity type="sev"><policy></policy></launchSecurity><domain><launchSecurity type="sev"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("launch security outside domain")
	}
	if invalidLaunchSecurityPolicy(`<domain><devices><launchSecurity type="sev"><policy></policy></launchSecurity></devices></domain>`) {
		t.Fatal("launch security not a direct child")
	}
	if !invalidLaunchSecurityPolicy(`<domain><launchSecurity type="sev"><policy type=""></policy></launchSecurity></domain>`) {
		t.Fatal("empty nested element is not policy text")
	}
	if invalidLaunchSecurityPolicy(`<domain><launchSecurity type="sev"><policy>0x1<note/></policy></launchSecurity></domain>`) {
		t.Fatal("nested note keeps a valid policy")
	}
	if invalidLaunchSecurityPolicy("<not") {
		t.Fatal("unreadable xml")
	}
	if invalidLaunchSecurityPolicy("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityPolicy(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityPolicy": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritypolicy", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全策略", "policy", "不显示策略", "不改启动安全", "data-tip", "没有写明启动安全类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "0x1") || strings.Contains(body, "policy=0x") {
		t.Fatal("notice showed a launch security policy as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritypolicy", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 policy") && strings.Contains(rendered.String(), "但仍没有可用策略") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 policy 元素、类型不是 sev 或 sev-snp，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
