package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityIDAuth(t *testing.T) {
	if invalidLaunchSecurityIDAuth(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><idAuth>abc</idAuth></launchSecurity></domain>`) {
		t.Fatal("non-empty id auth")
	}
	if invalidLaunchSecurityIDAuth(`<domain><launchSecurity type=" SEV-SNP "><policy>0x1</policy><idAuth> x </idAuth></launchSecurity></domain>`) {
		t.Fatal("trimmed non-empty id auth")
	}
	if invalidLaunchSecurityIDAuth(`<domain><launchSecurity type="sev"><policy>0x1</policy><idAuth></idAuth></launchSecurity></domain>`) {
		t.Fatal("sev is not sev-snp")
	}
	if invalidLaunchSecurityIDAuth(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("omitted id auth")
	}
	if invalidLaunchSecurityIDAuth(`<domain><launchSecurity type="s390-pv"><idAuth></idAuth></launchSecurity></domain>`) {
		t.Fatal("s390-pv")
	}
	if invalidLaunchSecurityIDAuth(`<domain><launchSecurity type="tdx"><idAuth></idAuth></launchSecurity></domain>`) {
		t.Fatal("tdx")
	}
	if invalidLaunchSecurityIDAuth(`<domain><launchSecurity><idAuth></idAuth></launchSecurity></domain>`) {
		t.Fatal("missing type")
	}
	if invalidLaunchSecurityIDAuth(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><guestVisibleWorkarounds></guestVisibleWorkarounds></launchSecurity></domain>`) {
		t.Fatal("guest workaround is not idAuth")
	}
	if invalidLaunchSecurityIDAuth(`<domain><launchSecurity type="sev-es"><idAuth></idAuth></launchSecurity></domain>`) {
		t.Fatal("sev-es")
	}
	if invalidLaunchSecurityIDAuth(`<domain></domain>`) {
		t.Fatal("empty domain")
	}
	if invalidLaunchSecurityIDAuth(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("blank type")
	}
	if invalidLaunchSecurityIDAuth(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("unrelated")
	}
	if !invalidLaunchSecurityIDAuth(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><idAuth></idAuth></launchSecurity></domain>`) {
		t.Fatal("empty id auth")
	}
	if !invalidLaunchSecurityIDAuth(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><idAuth>  </idAuth></launchSecurity></domain>`) {
		t.Fatal("whitespace id auth")
	}
	if invalidLaunchSecurityIDAuth(`<launchSecurity type="sev-snp"><idAuth></idAuth></launchSecurity><domain><launchSecurity type="sev-snp"><policy>0x1</policy><idAuth>abc</idAuth></launchSecurity></domain>`) {
		t.Fatal("id auth outside domain")
	}
	if invalidLaunchSecurityIDAuth(`<domain><devices><launchSecurity type="sev-snp"><idAuth></idAuth></launchSecurity></devices></domain>`) {
		t.Fatal("nested devices")
	}
	if !invalidLaunchSecurityIDAuth(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><idAuth>abc</idAuth><idAuth></idAuth></launchSecurity></domain>`) {
		t.Fatal("later empty id auth")
	}
	if invalidLaunchSecurityIDAuth(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><idAuth>abc</idAuth></launchSecurity><launchSecurity type="sev-snp"><policy>0x1</policy><idAuth>def</idAuth></launchSecurity></domain>`) {
		t.Fatal("later non-empty id auth")
	}
	if !invalidLaunchSecurityIDAuth(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><idAuth>abc</idAuth></launchSecurity><launchSecurity type="sev-snp"><policy>0x1</policy><idAuth></idAuth></launchSecurity></domain>`) {
		t.Fatal("later launch security empty id auth")
	}
	if invalidLaunchSecurityIDAuth(`<domain><launchSecurity type="sev-snp" idAuth=""><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("attribute is not the element")
	}
	if invalidLaunchSecurityIDAuth(`<domain><launchSecurity type="sev-snp" vcek="maybe"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("vcek is not idAuth")
	}
	if invalidLaunchSecurityIDAuth("<not") {
		t.Fatal("broken xml")
	}
	if invalidLaunchSecurityIDAuth("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityIDAuth(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityIDAuth": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityidauth", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全身份认证", "idAuth", "不显示身份认证", "不改启动安全", "data-tip", "没有写明启动安全身份块"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "idAuth>abc") || strings.Contains(body, "BEGIN CERTIFICATE") {
		t.Fatal("notice showed a launch security id auth value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityidauth", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 idAuth") && strings.Contains(rendered.String(), "但仍没有可用身份认证") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 idAuth 元素、类型不是 sev-snp，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
