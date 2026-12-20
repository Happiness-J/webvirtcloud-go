package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityCbitpos(t *testing.T) {
	if invalidLaunchSecurityCbitpos(`<domain><launchSecurity type="sev"><cbitpos>47</cbitpos></launchSecurity></domain>`) {
		t.Fatal("sev integer")
	}
	if invalidLaunchSecurityCbitpos(`<domain><launchSecurity type=" SEV-SNP "><cbitpos> 0 </cbitpos></launchSecurity></domain>`) {
		t.Fatal("trimmed sev-snp")
	}
	if invalidLaunchSecurityCbitpos(`<domain><launchSecurity type="sev"></launchSecurity></domain>`) {
		t.Fatal("omitted cbitpos")
	}
	if invalidLaunchSecurityCbitpos(`<domain><launchSecurity type="s390-pv"><cbitpos></cbitpos></launchSecurity></domain>`) {
		t.Fatal("s390-pv")
	}
	if invalidLaunchSecurityCbitpos(`<domain><launchSecurity type="tdx"><cbitpos>maybe</cbitpos></launchSecurity></domain>`) {
		t.Fatal("tdx")
	}
	if invalidLaunchSecurityCbitpos(`<domain><launchSecurity><cbitpos></cbitpos></launchSecurity></domain>`) {
		t.Fatal("omitted type")
	}
	if invalidLaunchSecurityCbitpos(`<domain><launchSecurity type="sev"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("policy is not cbitpos")
	}
	if invalidLaunchSecurityCbitpos(`<domain><launchSecurity type="sev-es"><cbitpos></cbitpos></launchSecurity></domain>`) {
		t.Fatal("unknown type")
	}
	if invalidLaunchSecurityCbitpos(`<domain></domain>`) {
		t.Fatal("omitted launch security")
	}
	if invalidLaunchSecurityCbitpos(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("empty type is not cbitpos")
	}
	if invalidLaunchSecurityCbitpos(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("performance event")
	}
	if !invalidLaunchSecurityCbitpos(`<domain><launchSecurity type="sev"><cbitpos></cbitpos></launchSecurity></domain>`) {
		t.Fatal("empty cbitpos")
	}
	if !invalidLaunchSecurityCbitpos(`<domain><launchSecurity type="sev"><cbitpos>  </cbitpos></launchSecurity></domain>`) {
		t.Fatal("blank cbitpos")
	}
	if !invalidLaunchSecurityCbitpos(`<domain><launchSecurity type="sev-snp"><cbitpos>-1</cbitpos></launchSecurity></domain>`) {
		t.Fatal("negative")
	}
	if !invalidLaunchSecurityCbitpos(`<domain><launchSecurity type="sev"><cbitpos>+1</cbitpos></launchSecurity></domain>`) {
		t.Fatal("signed")
	}
	if !invalidLaunchSecurityCbitpos(`<domain><launchSecurity type="sev"><cbitpos>1.0</cbitpos></launchSecurity></domain>`) {
		t.Fatal("decimal")
	}
	if !invalidLaunchSecurityCbitpos(`<domain><launchSecurity type="sev"><cbitpos>0x1</cbitpos></launchSecurity></domain>`) {
		t.Fatal("hex is not an integer")
	}
	if invalidLaunchSecurityCbitpos(`<launchSecurity type="sev"><cbitpos></cbitpos></launchSecurity><domain><launchSecurity type="sev"><cbitpos>47</cbitpos></launchSecurity></domain>`) {
		t.Fatal("launch security outside domain")
	}
	if invalidLaunchSecurityCbitpos(`<domain><devices><launchSecurity type="sev"><cbitpos></cbitpos></launchSecurity></devices></domain>`) {
		t.Fatal("launch security not a direct child")
	}
	if !invalidLaunchSecurityCbitpos(`<domain><launchSecurity type="sev"><cbitpos type=""></cbitpos></launchSecurity></domain>`) {
		t.Fatal("empty nested element is not cbitpos text")
	}
	if invalidLaunchSecurityCbitpos(`<domain><launchSecurity type="sev"><cbitpos>47<note/></cbitpos></launchSecurity></domain>`) {
		t.Fatal("nested note keeps a valid cbitpos")
	}
	if invalidLaunchSecurityCbitpos("<not") {
		t.Fatal("unreadable xml")
	}
	if invalidLaunchSecurityCbitpos("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityCbitpos(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityCbitpos": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritycbitpos", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全加密位", "cbitpos", "不显示位数", "不改启动安全", "data-tip", "没有写明启动安全策略"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "cbitpos=47") {
		t.Fatal("notice showed a launch security cbitpos as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritycbitpos", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 cbitpos") && strings.Contains(rendered.String(), "但仍没有可用加密位") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 cbitpos 元素、类型不是 sev 或 sev-snp，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
