package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidLaunchSecurityKernelHashes(t *testing.T) {
	if invalidLaunchSecurityKernelHashes(`<domain><launchSecurity type="sev" kernelHashes="yes"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("yes")
	}
	if invalidLaunchSecurityKernelHashes(`<domain><launchSecurity type=" SEV-SNP " kernelHashes=" NO "><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("trimmed no")
	}
	if invalidLaunchSecurityKernelHashes(`<domain><launchSecurity type="sev"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("omitted kernelHashes")
	}
	if invalidLaunchSecurityKernelHashes(`<domain><launchSecurity type="s390-pv" kernelHashes=""></launchSecurity></domain>`) {
		t.Fatal("s390-pv")
	}
	if invalidLaunchSecurityKernelHashes(`<domain><launchSecurity type="tdx" kernelHashes="maybe"></launchSecurity></domain>`) {
		t.Fatal("tdx")
	}
	if invalidLaunchSecurityKernelHashes(`<domain><launchSecurity kernelHashes=""></launchSecurity></domain>`) {
		t.Fatal("omitted type")
	}
	if invalidLaunchSecurityKernelHashes(`<domain><launchSecurity type="sev"><reducedPhysBits>1</reducedPhysBits></launchSecurity></domain>`) {
		t.Fatal("reducedPhysBits is not kernelHashes")
	}
	if invalidLaunchSecurityKernelHashes(`<domain><launchSecurity type="sev-es" kernelHashes=""></launchSecurity></domain>`) {
		t.Fatal("unknown type")
	}
	if invalidLaunchSecurityKernelHashes(`<domain></domain>`) {
		t.Fatal("omitted launch security")
	}
	if invalidLaunchSecurityKernelHashes(`<domain><launchSecurity type=""></launchSecurity></domain>`) {
		t.Fatal("empty type is not kernelHashes")
	}
	if invalidLaunchSecurityKernelHashes(`<domain><perf><event name=""/></perf></domain>`) {
		t.Fatal("performance event")
	}
	if !invalidLaunchSecurityKernelHashes(`<domain><launchSecurity type="sev" kernelHashes=""><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("empty kernelHashes")
	}
	if !invalidLaunchSecurityKernelHashes(`<domain><launchSecurity type="sev" kernelHashes="  "><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("blank kernelHashes")
	}
	if !invalidLaunchSecurityKernelHashes(`<domain><launchSecurity type="sev-snp" kernelHashes="true"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("true is not yes")
	}
	if !invalidLaunchSecurityKernelHashes(`<domain><launchSecurity type="sev" kernelHashes="1"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("numeric")
	}
	if !invalidLaunchSecurityKernelHashes(`<domain><launchSecurity type="sev" kernelHashes="on"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("on is not yes")
	}
	if invalidLaunchSecurityKernelHashes(`<launchSecurity type="sev" kernelHashes=""></launchSecurity><domain><launchSecurity type="sev" kernelHashes="yes"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("launch security outside domain")
	}
	if invalidLaunchSecurityKernelHashes(`<domain><devices><launchSecurity type="sev" kernelHashes=""></launchSecurity></devices></domain>`) {
		t.Fatal("launch security not a direct child")
	}
	if invalidLaunchSecurityKernelHashes(`<domain><launchSecurity type="sev" kernelHashes="yes"><kernelHashes></kernelHashes></launchSecurity></domain>`) {
		t.Fatal("nested element is not the attribute")
	}
	if invalidLaunchSecurityKernelHashes(`<domain><launchSecurity type="sev" kernelHashes="yes"><policy>0x1</policy></launchSecurity><launchSecurity type="sev-snp" kernelHashes="no"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("later valid switch")
	}
	if !invalidLaunchSecurityKernelHashes(`<domain><launchSecurity type="sev" kernelHashes="yes"><policy>0x1</policy></launchSecurity><launchSecurity type="sev-snp" kernelHashes="maybe"><policy>0x1</policy></launchSecurity></domain>`) {
		t.Fatal("later invalid switch")
	}
	if invalidLaunchSecurityKernelHashes("<not") {
		t.Fatal("unreadable xml")
	}
	if invalidLaunchSecurityKernelHashes("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidLaunchSecurityKernelHashes(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidLaunchSecurityKernelHashes": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritykernelhashes", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动安全内核哈希", "kernelHashes", "不显示开关", "不改启动安全", "data-tip", "没有写明启动安全物理位"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "kernelHashes=yes") || strings.Contains(body, "kernelHashes=\"yes\"") {
		t.Fatal("notice showed a launch security kernelHashes switch as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidlaunchsecuritykernelhashes", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 kernelHashes") && strings.Contains(rendered.String(), "但仍没有可用内核哈希") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有该属性、类型不是 sev 或 sev-snp，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
