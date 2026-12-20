package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecuritySession(t *testing.T) {
	if invalidLaunchSecuritySession(`<domain><launchSecurity type="sev"><policy>0x1</policy><session>abc</session></launchSecurity></domain>`) {
		t.Fatal("non-empty session")
	}
	if invalidLaunchSecuritySession(`<domain><launchSecurity type=" SEV "><policy>0x1</policy><session> x </session></launchSecurity></domain>`) {
		t.Fatal("trimmed non-empty session")
	}
	if invalidLaunchSecuritySession(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><session></session></launchSecurity></domain>`) {
		t.Fatal("sev-snp session is not this notice")
	}
	if invalidLaunchSecuritySession(`<domain><launchSecurity type="sev"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("omitted session")
	}
	if invalidLaunchSecuritySession(`<domain><launchSecurity type="s390-pv"><session></session></launchSecurity></domain>`) {
		t.Fatal("s390-pv")
	}
	if invalidLaunchSecuritySession(`<domain><launchSecurity type="tdx"><session></session></launchSecurity></domain>`) {
		t.Fatal("tdx")
	}
	if invalidLaunchSecuritySession(`<domain><launchSecurity><session></session></launchSecurity></domain>`) {
		t.Fatal("missing type")
	}
	if invalidLaunchSecuritySession(`<domain><launchSecurity type="sev"><policy>0x1</policy><dhCert></dhCert></launchSecurity></domain>`) {
		t.Fatal("dhCert is not session")
	}
	if invalidLaunchSecuritySession(`<domain><launchSecurity type="sev-es"><session></session></launchSecurity></domain>`) {
		t.Fatal("sev-es")
	}
	if invalidLaunchSecuritySession(`<domain></domain>`) {
		t.Fatal("empty domain")
	}
	if invalidLaunchSecuritySession(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("empty type is not session")
	}
	if invalidLaunchSecuritySession(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("perf is not session")
	}
	if !invalidLaunchSecuritySession(`<domain><launchSecurity type="sev"><policy>0x1</policy><session></session></launchSecurity></domain>`) {
		t.Fatal("empty session")
	}
	if !invalidLaunchSecuritySession(`<domain><launchSecurity type="sev"><policy>0x1</policy><session>  </session></launchSecurity></domain>`) {
		t.Fatal("blank session")
	}
	if invalidLaunchSecuritySession(`<launchSecurity type="sev"><session></session></launchSecurity><domain><launchSecurity type="sev"><policy>0x1</policy><session>abc</session></launchSecurity></domain>`) {
		t.Fatal("session outside domain")
	}
	if invalidLaunchSecuritySession(`<domain><devices><launchSecurity type="sev"><session></session></launchSecurity></devices></domain>`) {
		t.Fatal("nested launchSecurity")
	}
	if !invalidLaunchSecuritySession(`<domain><launchSecurity type="sev"><policy>0x1</policy><session>abc</session><session></session></launchSecurity></domain>`) {
		t.Fatal("second empty session")
	}
	if invalidLaunchSecuritySession(`<domain><launchSecurity type="sev"><policy>0x1</policy><session>abc</session></launchSecurity><launchSecurity type="sev"><policy>0x1</policy><session>def</session></launchSecurity></domain>`) {
		t.Fatal("later non-empty session")
	}
	if !invalidLaunchSecuritySession(`<domain><launchSecurity type="sev"><policy>0x1</policy><session>abc</session></launchSecurity><launchSecurity type="sev"><policy>0x1</policy><session></session></launchSecurity></domain>`) {
		t.Fatal("later empty session")
	}
	if invalidLaunchSecuritySession(`<domain><launchSecurity type="sev" session=""><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("attribute is not the element")
	}
	if invalidLaunchSecuritySession(`<domain><launchSecurity type="sev-snp" vcek="maybe"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("vcek is not session")
	}
	if invalidLaunchSecuritySession("<not") {
		t.Fatal("unreadable xml")
	}
	if invalidLaunchSecuritySession("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecuritySession(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecuritySession": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritysession", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全会话", "session", "不显示会话", "不改启动安全", "data-tip", "没有写明启动安全协商证书"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "session>abc") || strings.Contains(body, "BEGIN CERTIFICATE") {
		t.Fatal("notice showed a launch security certificate as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritysession", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 session") && strings.Contains(rendered.String(), "但仍没有可用会话") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 session 元素、类型不是 sev，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
