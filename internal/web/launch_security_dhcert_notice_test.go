package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityDHCert(t *testing.T) {
	if invalidLaunchSecurityDHCert(`<domain><launchSecurity type="sev"><policy>0x1</policy><dhCert>abc</dhCert></launchSecurity></domain>`) {
		t.Fatal("non-empty dhCert")
	}
	if invalidLaunchSecurityDHCert(`<domain><launchSecurity type=" SEV "><policy>0x1</policy><dhCert> x </dhCert></launchSecurity></domain>`) {
		t.Fatal("trimmed non-empty dhCert")
	}
	if invalidLaunchSecurityDHCert(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><dhCert></dhCert></launchSecurity></domain>`) {
		t.Fatal("sev-snp dhCert is not this notice")
	}
	if invalidLaunchSecurityDHCert(`<domain><launchSecurity type="sev"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("omitted dhCert")
	}
	if invalidLaunchSecurityDHCert(`<domain><launchSecurity type="s390-pv"><dhCert></dhCert></launchSecurity></domain>`) {
		t.Fatal("s390-pv")
	}
	if invalidLaunchSecurityDHCert(`<domain><launchSecurity type="tdx"><dhCert></dhCert></launchSecurity></domain>`) {
		t.Fatal("tdx")
	}
	if invalidLaunchSecurityDHCert(`<domain><launchSecurity><dhCert></dhCert></launchSecurity></domain>`) {
		t.Fatal("missing type")
	}
	if invalidLaunchSecurityDHCert(`<domain><launchSecurity type="sev"><policy>0x1</policy><handle></handle></launchSecurity></domain>`) {
		t.Fatal("handle is not dhCert")
	}
	if invalidLaunchSecurityDHCert(`<domain><launchSecurity type="sev-es"><dhCert></dhCert></launchSecurity></domain>`) {
		t.Fatal("sev-es")
	}
	if invalidLaunchSecurityDHCert(`<domain></domain>`) {
		t.Fatal("empty domain")
	}
	if invalidLaunchSecurityDHCert(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("empty type is not dhCert")
	}
	if invalidLaunchSecurityDHCert(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("perf is not dhCert")
	}
	if !invalidLaunchSecurityDHCert(`<domain><launchSecurity type="sev"><policy>0x1</policy><dhCert></dhCert></launchSecurity></domain>`) {
		t.Fatal("empty dhCert")
	}
	if !invalidLaunchSecurityDHCert(`<domain><launchSecurity type="sev"><policy>0x1</policy><dhCert>  </dhCert></launchSecurity></domain>`) {
		t.Fatal("blank dhCert")
	}
	if invalidLaunchSecurityDHCert(`<launchSecurity type="sev"><dhCert></dhCert></launchSecurity><domain><launchSecurity type="sev"><policy>0x1</policy><dhCert>abc</dhCert></launchSecurity></domain>`) {
		t.Fatal("dhCert outside domain")
	}
	if invalidLaunchSecurityDHCert(`<domain><devices><launchSecurity type="sev"><dhCert></dhCert></launchSecurity></devices></domain>`) {
		t.Fatal("nested launchSecurity")
	}
	if !invalidLaunchSecurityDHCert(`<domain><launchSecurity type="sev"><policy>0x1</policy><dhCert>abc</dhCert><dhCert></dhCert></launchSecurity></domain>`) {
		t.Fatal("second empty dhCert")
	}
	if invalidLaunchSecurityDHCert(`<domain><launchSecurity type="sev"><policy>0x1</policy><dhCert>abc</dhCert></launchSecurity><launchSecurity type="sev"><policy>0x1</policy><dhCert>def</dhCert></launchSecurity></domain>`) {
		t.Fatal("later non-empty dhCert")
	}
	if !invalidLaunchSecurityDHCert(`<domain><launchSecurity type="sev"><policy>0x1</policy><dhCert>abc</dhCert></launchSecurity><launchSecurity type="sev"><policy>0x1</policy><dhCert></dhCert></launchSecurity></domain>`) {
		t.Fatal("later empty dhCert")
	}
	if invalidLaunchSecurityDHCert(`<domain><launchSecurity type="sev" dhCert=""><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("attribute is not the element")
	}
	if invalidLaunchSecurityDHCert(`<domain><launchSecurity type="sev-snp" vcek="maybe"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("vcek is not dhCert")
	}
	if invalidLaunchSecurityDHCert("<not") {
		t.Fatal("unreadable xml")
	}
	if invalidLaunchSecurityDHCert("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityDHCert(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityDHCert": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritydhcert", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全协商证书", "dhCert", "不显示证书", "不改启动安全", "data-tip", "没有写明启动安全句柄"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "dhCert>abc") || strings.Contains(body, "BEGIN CERTIFICATE") {
		t.Fatal("notice showed a launch security certificate as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritydhcert", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 dhCert") && strings.Contains(rendered.String(), "但仍没有可用协商证书") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 dhCert 元素、类型不是 sev，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
