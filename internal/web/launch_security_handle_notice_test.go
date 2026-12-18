package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityHandle(t *testing.T) {
	if invalidLaunchSecurityHandle(`<domain><launchSecurity type="sev"><policy>0x1</policy><handle>1</handle></launchSecurity></domain>`) {
		t.Fatal("valid handle")
	}
	if invalidLaunchSecurityHandle(`<domain><launchSecurity type=" SEV "><policy>0x1</policy><handle> 0 </handle></launchSecurity></domain>`) {
		t.Fatal("trimmed valid handle")
	}
	if invalidLaunchSecurityHandle(`<domain><launchSecurity type="sev-snp"><policy>0x1</policy><handle></handle></launchSecurity></domain>`) {
		t.Fatal("sev-snp handle is not this notice")
	}
	if invalidLaunchSecurityHandle(`<domain><launchSecurity type="sev"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("omitted handle")
	}
	if invalidLaunchSecurityHandle(`<domain><launchSecurity type="s390-pv"><handle></handle></launchSecurity></domain>`) {
		t.Fatal("s390-pv")
	}
	if invalidLaunchSecurityHandle(`<domain><launchSecurity type="tdx"><handle>maybe</handle></launchSecurity></domain>`) {
		t.Fatal("tdx")
	}
	if invalidLaunchSecurityHandle(`<domain><launchSecurity><handle></handle></launchSecurity></domain>`) {
		t.Fatal("missing type")
	}
	if invalidLaunchSecurityHandle(`<domain><launchSecurity type="sev" authorKey="maybe"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("authorKey is not handle")
	}
	if invalidLaunchSecurityHandle(`<domain><launchSecurity type="sev-es"><handle></handle></launchSecurity></domain>`) {
		t.Fatal("sev-es")
	}
	if invalidLaunchSecurityHandle(`<domain></domain>`) {
		t.Fatal("empty domain")
	}
	if invalidLaunchSecurityHandle(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("empty type is not handle")
	}
	if invalidLaunchSecurityHandle(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("perf is not handle")
	}
	if !invalidLaunchSecurityHandle(`<domain><launchSecurity type="sev"><policy>0x1</policy><handle></handle></launchSecurity></domain>`) {
		t.Fatal("empty handle")
	}
	if !invalidLaunchSecurityHandle(`<domain><launchSecurity type="sev"><policy>0x1</policy><handle>  </handle></launchSecurity></domain>`) {
		t.Fatal("blank handle")
	}
	if !invalidLaunchSecurityHandle(`<domain><launchSecurity type="sev"><policy>0x1</policy><handle>-1</handle></launchSecurity></domain>`) {
		t.Fatal("negative handle")
	}
	if !invalidLaunchSecurityHandle(`<domain><launchSecurity type="sev"><policy>0x1</policy><handle>1.5</handle></launchSecurity></domain>`) {
		t.Fatal("fractional handle")
	}
	if !invalidLaunchSecurityHandle(`<domain><launchSecurity type="sev"><policy>0x1</policy><handle>0x1</handle></launchSecurity></domain>`) {
		t.Fatal("hex handle")
	}
	if invalidLaunchSecurityHandle(`<launchSecurity type="sev"><handle></handle></launchSecurity><domain><launchSecurity type="sev"><policy>0x1</policy><handle>1</handle></launchSecurity></domain>`) {
		t.Fatal("handle outside domain")
	}
	if invalidLaunchSecurityHandle(`<domain><devices><launchSecurity type="sev"><handle></handle></launchSecurity></devices></domain>`) {
		t.Fatal("nested launchSecurity")
	}
	if !invalidLaunchSecurityHandle(`<domain><launchSecurity type="sev"><policy>0x1</policy><handle>1</handle><handle></handle></launchSecurity></domain>`) {
		t.Fatal("second empty handle")
	}
	if invalidLaunchSecurityHandle(`<domain><launchSecurity type="sev"><policy>0x1</policy><handle>1</handle></launchSecurity><launchSecurity type="sev"><policy>0x1</policy><handle>2</handle></launchSecurity></domain>`) {
		t.Fatal("later valid handle")
	}
	if !invalidLaunchSecurityHandle(`<domain><launchSecurity type="sev"><policy>0x1</policy><handle>1</handle></launchSecurity><launchSecurity type="sev"><policy>0x1</policy><handle>no</handle></launchSecurity></domain>`) {
		t.Fatal("later invalid handle")
	}
	if invalidLaunchSecurityHandle(`<domain><launchSecurity type="sev-snp" vcek="maybe"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("vcek is not handle")
	}
	if invalidLaunchSecurityHandle("<not") {
		t.Fatal("unreadable xml")
	}
	if invalidLaunchSecurityHandle("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityHandle(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityHandle": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityhandle", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全句柄", "handle", "不显示句柄", "不改启动安全", "data-tip", "没有写明启动安全作者密钥"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "handle=1") || strings.Contains(body, "handle>1") {
		t.Fatal("notice showed a launch security handle as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityhandle", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 handle") && strings.Contains(rendered.String(), "但仍没有可用句柄") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 handle 元素、类型不是 sev，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
