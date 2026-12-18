package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityGuestWorkaround(t *testing.T) {
	if invalidLaunchSecurityGuestWorkaround(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><guestVisibleWorkarounds>abc</guestVisibleWorkarounds></launchSecurity></domain>`) {
		t.Fatal("non-empty workaround")
	}
	if invalidLaunchSecurityGuestWorkaround(`<domain><launchSecurity type=" SEV-SNP "><policy>0x1</policy><guestVisibleWorkarounds> x </guestVisibleWorkarounds></launchSecurity></domain>`) {
		t.Fatal("trimmed non-empty workaround")
	}
	if invalidLaunchSecurityGuestWorkaround(`<domain><launchSecurity type="sev"><policy>0x1</policy><guestVisibleWorkarounds></guestVisibleWorkarounds></launchSecurity></domain>`) {
		t.Fatal("sev is not sev-snp")
	}
	if invalidLaunchSecurityGuestWorkaround(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("omitted workaround")
	}
	if invalidLaunchSecurityGuestWorkaround(`<domain><launchSecurity type="s390-pv"><guestVisibleWorkarounds></guestVisibleWorkarounds></launchSecurity></domain>`) {
		t.Fatal("s390-pv")
	}
	if invalidLaunchSecurityGuestWorkaround(`<domain><launchSecurity type="tdx"><guestVisibleWorkarounds></guestVisibleWorkarounds></launchSecurity></domain>`) {
		t.Fatal("tdx")
	}
	if invalidLaunchSecurityGuestWorkaround(`<domain><launchSecurity><guestVisibleWorkarounds></guestVisibleWorkarounds></launchSecurity></domain>`) {
		t.Fatal("missing type")
	}
	if invalidLaunchSecurityGuestWorkaround(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><session></session></launchSecurity></domain>`) {
		t.Fatal("session is not guestVisibleWorkarounds")
	}
	if invalidLaunchSecurityGuestWorkaround(`<domain><launchSecurity type="sev-es"><guestVisibleWorkarounds></guestVisibleWorkarounds></launchSecurity></domain>`) {
		t.Fatal("sev-es")
	}
	if invalidLaunchSecurityGuestWorkaround(`<domain></domain>`) {
		t.Fatal("empty domain")
	}
	if invalidLaunchSecurityGuestWorkaround(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("blank type")
	}
	if invalidLaunchSecurityGuestWorkaround(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("unrelated")
	}
	if !invalidLaunchSecurityGuestWorkaround(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><guestVisibleWorkarounds></guestVisibleWorkarounds></launchSecurity></domain>`) {
		t.Fatal("empty workaround")
	}
	if !invalidLaunchSecurityGuestWorkaround(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><guestVisibleWorkarounds>  </guestVisibleWorkarounds></launchSecurity></domain>`) {
		t.Fatal("whitespace workaround")
	}
	if invalidLaunchSecurityGuestWorkaround(`<launchSecurity type="sev-snp"><guestVisibleWorkarounds></guestVisibleWorkarounds></launchSecurity><domain><launchSecurity type="sev-snp"><policy>0x1</policy><guestVisibleWorkarounds>abc</guestVisibleWorkarounds></launchSecurity></domain>`) {
		t.Fatal("workaround outside domain")
	}
	if invalidLaunchSecurityGuestWorkaround(`<domain><devices><launchSecurity type="sev-snp"><guestVisibleWorkarounds></guestVisibleWorkarounds></launchSecurity></devices></domain>`) {
		t.Fatal("nested devices")
	}
	if !invalidLaunchSecurityGuestWorkaround(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><guestVisibleWorkarounds>abc</guestVisibleWorkarounds><guestVisibleWorkarounds></guestVisibleWorkarounds></launchSecurity></domain>`) {
		t.Fatal("later empty workaround")
	}
	if invalidLaunchSecurityGuestWorkaround(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><guestVisibleWorkarounds>abc</guestVisibleWorkarounds></launchSecurity><launchSecurity type="sev-snp"><policy>0x1</policy><guestVisibleWorkarounds>def</guestVisibleWorkarounds></launchSecurity></domain>`) {
		t.Fatal("later non-empty workaround")
	}
	if !invalidLaunchSecurityGuestWorkaround(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><guestVisibleWorkarounds>abc</guestVisibleWorkarounds></launchSecurity><launchSecurity type="sev-snp"><policy>0x1</policy><guestVisibleWorkarounds></guestVisibleWorkarounds></launchSecurity></domain>`) {
		t.Fatal("later launch security empty workaround")
	}
	if invalidLaunchSecurityGuestWorkaround(`<domain><launchSecurity type="sev-snp" guestVisibleWorkarounds=""><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("attribute is not the element")
	}
	if invalidLaunchSecurityGuestWorkaround(`<domain><launchSecurity type="sev-snp" vcek="maybe"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("vcek is not guestVisibleWorkarounds")
	}
	if invalidLaunchSecurityGuestWorkaround("<not") {
		t.Fatal("broken xml")
	}
	if invalidLaunchSecurityGuestWorkaround("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityGuestWorkaround(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityGuestWorkaround": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityguestworkaround", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全客户机变通", "guestVisibleWorkarounds", "不显示变通", "不改启动安全", "data-tip", "没有写明启动安全会话"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "guestVisibleWorkarounds>abc") || strings.Contains(body, "BEGIN CERTIFICATE") {
		t.Fatal("notice showed a launch security workaround as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityguestworkaround", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 guestVisibleWorkarounds") && strings.Contains(rendered.String(), "但仍没有可用客户机变通") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 guestVisibleWorkarounds 元素、类型不是 sev-snp，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
