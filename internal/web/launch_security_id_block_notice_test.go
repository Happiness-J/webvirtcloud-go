package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityIDBlock(t *testing.T) {
	if invalidLaunchSecurityIDBlock(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><idBlock>abc</idBlock></launchSecurity></domain>`) {
		t.Fatal("non-empty id block")
	}
	if invalidLaunchSecurityIDBlock(`<domain><launchSecurity type=" SEV-SNP "><policy>0x1</policy><idBlock> x </idBlock></launchSecurity></domain>`) {
		t.Fatal("trimmed non-empty id block")
	}
	if invalidLaunchSecurityIDBlock(`<domain><launchSecurity type="sev"><policy>0x1</policy><idBlock></idBlock></launchSecurity></domain>`) {
		t.Fatal("sev is not sev-snp")
	}
	if invalidLaunchSecurityIDBlock(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("omitted id block")
	}
	if invalidLaunchSecurityIDBlock(`<domain><launchSecurity type="s390-pv"><idBlock></idBlock></launchSecurity></domain>`) {
		t.Fatal("s390-pv")
	}
	if invalidLaunchSecurityIDBlock(`<domain><launchSecurity type="tdx"><idBlock></idBlock></launchSecurity></domain>`) {
		t.Fatal("tdx")
	}
	if invalidLaunchSecurityIDBlock(`<domain><launchSecurity><idBlock></idBlock></launchSecurity></domain>`) {
		t.Fatal("missing type")
	}
	if invalidLaunchSecurityIDBlock(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><guestVisibleWorkarounds></guestVisibleWorkarounds></launchSecurity></domain>`) {
		t.Fatal("guest workaround is not idBlock")
	}
	if invalidLaunchSecurityIDBlock(`<domain><launchSecurity type="sev-es"><idBlock></idBlock></launchSecurity></domain>`) {
		t.Fatal("sev-es")
	}
	if invalidLaunchSecurityIDBlock(`<domain></domain>`) {
		t.Fatal("empty domain")
	}
	if invalidLaunchSecurityIDBlock(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("blank type")
	}
	if invalidLaunchSecurityIDBlock(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("unrelated")
	}
	if !invalidLaunchSecurityIDBlock(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><idBlock></idBlock></launchSecurity></domain>`) {
		t.Fatal("empty id block")
	}
	if !invalidLaunchSecurityIDBlock(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><idBlock>  </idBlock></launchSecurity></domain>`) {
		t.Fatal("whitespace id block")
	}
	if invalidLaunchSecurityIDBlock(`<launchSecurity type="sev-snp"><idBlock></idBlock></launchSecurity><domain><launchSecurity type="sev-snp"><policy>0x1</policy><idBlock>abc</idBlock></launchSecurity></domain>`) {
		t.Fatal("id block outside domain")
	}
	if invalidLaunchSecurityIDBlock(`<domain><devices><launchSecurity type="sev-snp"><idBlock></idBlock></launchSecurity></devices></domain>`) {
		t.Fatal("nested devices")
	}
	if !invalidLaunchSecurityIDBlock(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><idBlock>abc</idBlock><idBlock></idBlock></launchSecurity></domain>`) {
		t.Fatal("later empty id block")
	}
	if invalidLaunchSecurityIDBlock(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><idBlock>abc</idBlock></launchSecurity><launchSecurity type="sev-snp"><policy>0x1</policy><idBlock>def</idBlock></launchSecurity></domain>`) {
		t.Fatal("later non-empty id block")
	}
	if !invalidLaunchSecurityIDBlock(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><idBlock>abc</idBlock></launchSecurity><launchSecurity type="sev-snp"><policy>0x1</policy><idBlock></idBlock></launchSecurity></domain>`) {
		t.Fatal("later launch security empty id block")
	}
	if invalidLaunchSecurityIDBlock(`<domain><launchSecurity type="sev-snp" idBlock=""><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("attribute is not the element")
	}
	if invalidLaunchSecurityIDBlock(`<domain><launchSecurity type="sev-snp" vcek="maybe"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("vcek is not idBlock")
	}
	if invalidLaunchSecurityIDBlock("<not") {
		t.Fatal("broken xml")
	}
	if invalidLaunchSecurityIDBlock("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityIDBlock(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityIDBlock": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityidblock", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全身份块", "idBlock", "不显示身份块", "不改启动安全", "data-tip", "没有写明启动安全客户机变通"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "idBlock>abc") || strings.Contains(body, "BEGIN CERTIFICATE") {
		t.Fatal("notice showed a launch security id block as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityidblock", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 idBlock") && strings.Contains(rendered.String(), "但仍没有可用身份块") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 idBlock 元素、类型不是 sev-snp，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
