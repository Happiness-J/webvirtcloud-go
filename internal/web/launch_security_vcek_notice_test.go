package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityVCEK(t *testing.T) {
	if invalidLaunchSecurityVCEK(`<domain><launchSecurity type="sev-snp" vcek="yes"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("yes")
	}
	if invalidLaunchSecurityVCEK(`<domain><launchSecurity type=" SEV-SNP " vcek=" NO "><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("trimmed no")
	}
	if invalidLaunchSecurityVCEK(`<domain><launchSecurity type="sev" vcek=""><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("sev is not sev-snp")
	}
	if invalidLaunchSecurityVCEK(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("omitted vcek")
	}
	if invalidLaunchSecurityVCEK(`<domain><launchSecurity type="s390-pv" vcek=""></launchSecurity></domain>`) {
		t.Fatal("s390-pv")
	}
	if invalidLaunchSecurityVCEK(`<domain><launchSecurity type="tdx" vcek="maybe"></launchSecurity></domain>`) {
		t.Fatal("tdx")
	}
	if invalidLaunchSecurityVCEK(`<domain><launchSecurity vcek=""></launchSecurity></domain>`) {
		t.Fatal("omitted type")
	}
	if invalidLaunchSecurityVCEK(`<domain><launchSecurity type="sev-snp"><hostData></hostData></launchSecurity></domain>`) {
		t.Fatal("hostData is not vcek")
	}
	if invalidLaunchSecurityVCEK(`<domain><launchSecurity type="sev-es" vcek=""></launchSecurity></domain>`) {
		t.Fatal("unknown type")
	}
	if invalidLaunchSecurityVCEK(`<domain></domain>`) {
		t.Fatal("omitted launch security")
	}
	if invalidLaunchSecurityVCEK(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("empty type is not vcek")
	}
	if invalidLaunchSecurityVCEK(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("performance event")
	}
	if !invalidLaunchSecurityVCEK(`<domain><launchSecurity type="sev-snp" vcek=""><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("empty vcek")
	}
	if !invalidLaunchSecurityVCEK(`<domain><launchSecurity type="sev-snp" vcek="  "><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("blank vcek")
	}
	if !invalidLaunchSecurityVCEK(`<domain><launchSecurity type="sev-snp" vcek="true"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("true is not yes")
	}
	if !invalidLaunchSecurityVCEK(`<domain><launchSecurity type="sev-snp" vcek="1"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("numeric")
	}
	if !invalidLaunchSecurityVCEK(`<domain><launchSecurity type="sev-snp" vcek="on"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("on is not yes")
	}
	if invalidLaunchSecurityVCEK(`<launchSecurity type="sev-snp" vcek=""></launchSecurity><domain><launchSecurity type="sev-snp" vcek="yes"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("launch security outside domain")
	}
	if invalidLaunchSecurityVCEK(`<domain><devices><launchSecurity type="sev-snp" vcek=""></launchSecurity></devices></domain>`) {
		t.Fatal("launch security not a direct child")
	}
	if invalidLaunchSecurityVCEK(`<domain><launchSecurity type="sev-snp" vcek="yes"><vcek></vcek></launchSecurity></domain>`) {
		t.Fatal("nested element is not the attribute")
	}
	if invalidLaunchSecurityVCEK(`<domain><launchSecurity type="sev-snp" vcek="yes"><policy>0x1</policy></launchSecurity><launchSecurity type="sev-snp" vcek="no"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("later valid switch")
	}
	if !invalidLaunchSecurityVCEK(`<domain><launchSecurity type="sev-snp" vcek="yes"><policy>0x1</policy></launchSecurity><launchSecurity type="sev-snp" vcek="maybe"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("later invalid switch")
	}
	if invalidLaunchSecurityVCEK(`<domain><launchSecurity type="sev-snp" authorKey="maybe"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("authorKey is not vcek")
	}
	if invalidLaunchSecurityVCEK("<not") {
		t.Fatal("unreadable xml")
	}
	if invalidLaunchSecurityVCEK("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityVCEK(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityVCEK": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityvcek", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全版本化芯片密钥", "vcek", "不显示开关", "不改启动安全", "data-tip", "没有写明启动安全主机数据"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "vcek=yes") || strings.Contains(body, "vcek=\"yes\"") {
		t.Fatal("notice showed a launch security vcek switch as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityvcek", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 vcek") && strings.Contains(rendered.String(), "但仍没有可用版本化芯片密钥") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有该属性、类型不是 sev-snp，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
