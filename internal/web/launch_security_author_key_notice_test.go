package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityAuthorKey(t *testing.T) {
	if invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type="sev-snp" authorKey="yes"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("yes")
	}
	if invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type=" SEV-SNP " authorKey=" NO "><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("trimmed no")
	}
	if invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type="sev" authorKey=""><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("sev is not sev-snp")
	}
	if invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("omitted authorKey")
	}
	if invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type="s390-pv" authorKey=""></launchSecurity></domain>`) {
		t.Fatal("s390-pv")
	}
	if invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type="tdx" authorKey="maybe"></launchSecurity></domain>`) {
		t.Fatal("tdx")
	}
	if invalidLaunchSecurityAuthorKey(`<domain><launchSecurity authorKey=""></launchSecurity></domain>`) {
		t.Fatal("omitted type")
	}
	if invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type="sev-snp" kernelHashes="maybe"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("kernelHashes is not authorKey")
	}
	if invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type="sev-es" authorKey=""></launchSecurity></domain>`) {
		t.Fatal("unknown type")
	}
	if invalidLaunchSecurityAuthorKey(`<domain></domain>`) {
		t.Fatal("omitted launch security")
	}
	if invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("empty type is not authorKey")
	}
	if invalidLaunchSecurityAuthorKey(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("performance event")
	}
	if !invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type="sev-snp" authorKey=""><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("empty authorKey")
	}
	if !invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type="sev-snp" authorKey="  "><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("blank authorKey")
	}
	if !invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type="sev-snp" authorKey="true"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("true is not yes")
	}
	if !invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type="sev-snp" authorKey="1"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("numeric")
	}
	if !invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type="sev-snp" authorKey="on"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("on is not yes")
	}
	if invalidLaunchSecurityAuthorKey(`<launchSecurity type="sev-snp" authorKey=""></launchSecurity><domain><launchSecurity type="sev-snp" authorKey="yes"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("launch security outside domain")
	}
	if invalidLaunchSecurityAuthorKey(`<domain><devices><launchSecurity type="sev-snp" authorKey=""></launchSecurity></devices></domain>`) {
		t.Fatal("launch security not a direct child")
	}
	if invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type="sev-snp" authorKey="yes"><authorKey></authorKey></launchSecurity></domain>`) {
		t.Fatal("nested element is not the attribute")
	}
	if invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type="sev-snp" authorKey="yes"><policy>0x1</policy></launchSecurity><launchSecurity type="sev-snp" authorKey="no"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("later valid switch")
	}
	if !invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type="sev-snp" authorKey="yes"><policy>0x1</policy></launchSecurity><launchSecurity type="sev-snp" authorKey="maybe"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("later invalid switch")
	}
	if invalidLaunchSecurityAuthorKey(`<domain><launchSecurity type="sev-snp" vcek="maybe"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("vcek is not authorKey")
	}
	if invalidLaunchSecurityAuthorKey("<not") {
		t.Fatal("unreadable xml")
	}
	if invalidLaunchSecurityAuthorKey("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityAuthorKey(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityAuthorKey": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityauthorkey", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全作者密钥", "authorKey", "不显示开关", "不改启动安全", "data-tip", "没有写明启动安全内核哈希"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "authorKey=yes") || strings.Contains(body, "authorKey=\"yes\"") {
		t.Fatal("notice showed a launch security authorKey switch as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityauthorkey", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 authorKey") && strings.Contains(rendered.String(), "但仍没有可用作者密钥") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有该属性、类型不是 sev-snp，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
