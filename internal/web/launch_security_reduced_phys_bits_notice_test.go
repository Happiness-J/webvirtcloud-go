package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityReducedPhysBits(t *testing.T) {
	if invalidLaunchSecurityReducedPhysBits(`<domain><launchSecurity type="sev"><reducedPhysBits>1</reducedPhysBits></launchSecurity></domain>`) {
		t.Fatal("sev integer")
	}
	if invalidLaunchSecurityReducedPhysBits(`<domain><launchSecurity type=" SEV-SNP "><reducedPhysBits> 0 </reducedPhysBits></launchSecurity></domain>`) {
		t.Fatal("trimmed sev-snp")
	}
	if invalidLaunchSecurityReducedPhysBits(`<domain><launchSecurity type="sev"></launchSecurity></domain>`) {
		t.Fatal("omitted reducedPhysBits")
	}
	if invalidLaunchSecurityReducedPhysBits(`<domain><launchSecurity type="s390-pv"><reducedPhysBits></reducedPhysBits></launchSecurity></domain>`) {
		t.Fatal("s390-pv")
	}
	if invalidLaunchSecurityReducedPhysBits(`<domain><launchSecurity type="tdx"><reducedPhysBits>maybe</reducedPhysBits></launchSecurity></domain>`) {
		t.Fatal("tdx")
	}
	if invalidLaunchSecurityReducedPhysBits(`<domain><launchSecurity><reducedPhysBits></reducedPhysBits></launchSecurity></domain>`) {
		t.Fatal("omitted type")
	}
	if invalidLaunchSecurityReducedPhysBits(`<domain><launchSecurity type="sev"><cbitpos>47</cbitpos></launchSecurity></domain>`) {
		t.Fatal("cbitpos is not reducedPhysBits")
	}
	if invalidLaunchSecurityReducedPhysBits(`<domain><launchSecurity type="sev-es"><reducedPhysBits></reducedPhysBits></launchSecurity></domain>`) {
		t.Fatal("unknown type")
	}
	if invalidLaunchSecurityReducedPhysBits(`<domain></domain>`) {
		t.Fatal("omitted launch security")
	}
	if invalidLaunchSecurityReducedPhysBits(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("empty type is not reducedPhysBits")
	}
	if invalidLaunchSecurityReducedPhysBits(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("performance event")
	}
	if !invalidLaunchSecurityReducedPhysBits(`<domain><launchSecurity type="sev"><reducedPhysBits></reducedPhysBits></launchSecurity></domain>`) {
		t.Fatal("empty reducedPhysBits")
	}
	if !invalidLaunchSecurityReducedPhysBits(`<domain><launchSecurity type="sev"><reducedPhysBits>  </reducedPhysBits></launchSecurity></domain>`) {
		t.Fatal("blank reducedPhysBits")
	}
	if !invalidLaunchSecurityReducedPhysBits(`<domain><launchSecurity type="sev-snp"><reducedPhysBits>-1</reducedPhysBits></launchSecurity></domain>`) {
		t.Fatal("negative")
	}
	if !invalidLaunchSecurityReducedPhysBits(`<domain><launchSecurity type="sev"><reducedPhysBits>+1</reducedPhysBits></launchSecurity></domain>`) {
		t.Fatal("signed")
	}
	if !invalidLaunchSecurityReducedPhysBits(`<domain><launchSecurity type="sev"><reducedPhysBits>1.0</reducedPhysBits></launchSecurity></domain>`) {
		t.Fatal("decimal")
	}
	if !invalidLaunchSecurityReducedPhysBits(`<domain><launchSecurity type="sev"><reducedPhysBits>0x1</reducedPhysBits></launchSecurity></domain>`) {
		t.Fatal("hex is not an integer")
	}
	if invalidLaunchSecurityReducedPhysBits(`<launchSecurity type="sev"><reducedPhysBits></reducedPhysBits></launchSecurity><domain><launchSecurity type="sev"><reducedPhysBits>1</reducedPhysBits></launchSecurity></domain>`) {
		t.Fatal("launch security outside domain")
	}
	if invalidLaunchSecurityReducedPhysBits(`<domain><devices><launchSecurity type="sev"><reducedPhysBits></reducedPhysBits></launchSecurity></devices></domain>`) {
		t.Fatal("launch security not a direct child")
	}
	if !invalidLaunchSecurityReducedPhysBits(`<domain><launchSecurity type="sev"><reducedPhysBits type=""></reducedPhysBits></launchSecurity></domain>`) {
		t.Fatal("empty nested element is not reducedPhysBits text")
	}
	if invalidLaunchSecurityReducedPhysBits(`<domain><launchSecurity type="sev"><reducedPhysBits>1<note/></reducedPhysBits></launchSecurity></domain>`) {
		t.Fatal("nested note keeps a valid reducedPhysBits")
	}
	if invalidLaunchSecurityReducedPhysBits("<not") {
		t.Fatal("unreadable xml")
	}
	if invalidLaunchSecurityReducedPhysBits("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityReducedPhysBits(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityReducedPhysBits": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityreducedphysbits", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全物理位", "reducedPhysBits", "不显示位数", "不改启动安全", "data-tip", "没有写明启动安全加密位"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "reducedPhysBits=1") {
		t.Fatal("notice showed a launch security reducedPhysBits as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecurityreducedphysbits", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 reducedPhysBits") && strings.Contains(rendered.String(), "但仍没有可用物理位") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 reducedPhysBits 元素、类型不是 sev 或 sev-snp，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
