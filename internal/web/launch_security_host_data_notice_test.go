package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityHostData(t *testing.T) {
	if invalidLaunchSecurityHostData(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><hostData>abc</hostData></launchSecurity></domain>`) {
		t.Fatal("non-empty host data")
	}
	if invalidLaunchSecurityHostData(`<domain><launchSecurity type=" SEV-SNP "><policy>0x1</policy><hostData> x </hostData></launchSecurity></domain>`) {
		t.Fatal("trimmed non-empty host data")
	}
	if invalidLaunchSecurityHostData(`<domain><launchSecurity type="sev"><policy>0x1</policy><hostData></hostData></launchSecurity></domain>`) {
		t.Fatal("sev host data")
	}
	if invalidLaunchSecurityHostData(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("omitted host data")
	}
	if invalidLaunchSecurityHostData(`<domain><launchSecurity type="s390-pv"><hostData></hostData></launchSecurity></domain>`) {
		t.Fatal("s390 host data")
	}
	if invalidLaunchSecurityHostData(`<domain><launchSecurity type="tdx"><hostData></hostData></launchSecurity></domain>`) {
		t.Fatal("tdx host data")
	}
	if invalidLaunchSecurityHostData(`<domain><launchSecurity><hostData></hostData></launchSecurity></domain>`) {
		t.Fatal("missing type")
	}
	if invalidLaunchSecurityHostData(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><idAuth></idAuth></launchSecurity></domain>`) {
		t.Fatal("id auth is not hostData")
	}
	if invalidLaunchSecurityHostData(`<domain><launchSecurity type="sev-es"><hostData></hostData></launchSecurity></domain>`) {
		t.Fatal("sev-es host data")
	}
	if invalidLaunchSecurityHostData(`<domain></domain>`) {
		t.Fatal("empty domain")
	}
	if invalidLaunchSecurityHostData(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("empty type")
	}
	if invalidLaunchSecurityHostData(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("unrelated event")
	}
	if !invalidLaunchSecurityHostData(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><hostData></hostData></launchSecurity></domain>`) {
		t.Fatal("empty host data")
	}
	if !invalidLaunchSecurityHostData(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><hostData>  </hostData></launchSecurity></domain>`) {
		t.Fatal("whitespace host data")
	}
	if invalidLaunchSecurityHostData(`<launchSecurity type="sev-snp"><hostData></hostData></launchSecurity><domain><launchSecurity type="sev-snp"><policy>0x1</policy><hostData>abc</hostData></launchSecurity></domain>`) {
		t.Fatal("host data outside domain")
	}
	if invalidLaunchSecurityHostData(`<domain><devices><launchSecurity type="sev-snp"><hostData></hostData></launchSecurity></devices></domain>`) {
		t.Fatal("nested host data")
	}
	if !invalidLaunchSecurityHostData(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><hostData>abc</hostData><hostData></hostData></launchSecurity></domain>`) {
		t.Fatal("later empty host data")
	}
	if invalidLaunchSecurityHostData(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><hostData>abc</hostData></launchSecurity><launchSecurity type="sev-snp"><policy>0x1</policy><hostData>def</hostData></launchSecurity></domain>`) {
		t.Fatal("later non-empty host data")
	}
	if !invalidLaunchSecurityHostData(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><hostData>abc</hostData></launchSecurity><launchSecurity type="sev-snp"><policy>0x1</policy><hostData></hostData></launchSecurity></domain>`) {
		t.Fatal("later launch security empty host data")
	}
	if invalidLaunchSecurityHostData(`<domain><launchSecurity type="sev-snp" hostData=""><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("attribute is not an element")
	}
	if invalidLaunchSecurityHostData(`<domain><launchSecurity type="sev-snp" vcek="maybe"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("vcek is not hostData")
	}
	if invalidLaunchSecurityHostData("<not") {
		t.Fatal("broken xml")
	}
	if invalidLaunchSecurityHostData("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityHostData(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityHostData": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityhostdata", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全主机数据", "hostData", "不显示主机数据", "不改启动安全", "data-tip", "没有写明启动安全身份认证"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "hostData>abc") || strings.Contains(body, "BEGIN CERTIFICATE") {
		t.Fatal("notice showed a launch security host data value")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityhostdata", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 hostData") && strings.Contains(rendered.String(), "但仍没有可用主机数据") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 hostData 元素、类型不是 sev-snp，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
