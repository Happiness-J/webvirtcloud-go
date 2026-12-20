package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidSMBIOSMode(t *testing.T) {
	if invalidSMBIOSMode(`<domain><os><smbios mode="emulate"/></os></domain>`) {
		t.Fatal("emulate is a usable smbios mode")
	}
	if invalidSMBIOSMode(`<domain><os><smbios mode=" host "/></os></domain>`) {
		t.Fatal("trimmed host is a usable smbios mode")
	}
	if invalidSMBIOSMode(`<domain><os><smbios mode="Sysinfo"/></os></domain>`) {
		t.Fatal("mixed case sysinfo is a usable smbios mode")
	}
	if !invalidSMBIOSMode(`<domain><os><smbios mode=""/></os></domain>`) {
		t.Fatal("empty mode")
	}
	if !invalidSMBIOSMode(`<domain><os><smbios mode="maybe"/></os></domain>`) {
		t.Fatal("unknown mode")
	}
	if !invalidSMBIOSMode(`<domain><os><smbios mode=" emulate host "/></os></domain>`) {
		t.Fatal("combined value")
	}
	if invalidSMBIOSMode(`<domain><os><smbios/></os></domain>`) {
		t.Fatal("missing mode attribute")
	}
	if invalidSMBIOSMode(`<domain><os><type>hvm</type></os></domain>`) {
		t.Fatal("omitted smbios")
	}
	if invalidSMBIOSMode(`<domain><os><bootmenu timeout="maybe"/></os></domain>`) {
		t.Fatal("boot menu timeout is not an smbios mode")
	}
	if invalidSMBIOSMode(`<domain><sysinfo type="smbios"><system><entry name="manufacturer">vendor</entry></system></sysinfo></domain>`) {
		t.Fatal("sysinfo smbios is not an os smbios mode")
	}
	if invalidSMBIOSMode(`<domain><devices><smbios mode="maybe"/></devices></domain>`) {
		t.Fatal("smbios outside os")
	}
	if invalidSMBIOSMode(`<domain></domain>`) {
		t.Fatal("no os")
	}
	if invalidSMBIOSMode(`<domain><os><smbios mode="emulate"></os>`) {
		t.Fatal("unreadable xml")
	}
	if invalidSMBIOSMode("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidSMBIOSMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidSMBIOSMode": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidsmbiosmode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 SMBIOS 模式", "smbios", "mode", "emulate", "host", "sysinfo", "不显示模式", "不改 SMBIOS", "data-tip", "没有写明启动菜单超时"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, ">maybe<") || strings.Contains(body, "mode=") || strings.Contains(body, "timeout=") {
		t.Fatal("notice showed a mode, timeout, or attribute as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidsmbiosmode", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "定义读不到") {
		t.Fatal(rendered.String())
	}
}
