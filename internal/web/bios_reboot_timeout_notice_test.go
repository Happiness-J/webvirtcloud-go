package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidBIOSRebootTimeout(t *testing.T) {
	if invalidBIOSRebootTimeout(`<domain><os><bios rebootTimeout="-1"/></os></domain>`) {
		t.Fatal("-1 is a usable bios reboot timeout")
	}
	if invalidBIOSRebootTimeout(`<domain><os><bios rebootTimeout=" 0 "/></os></domain>`) {
		t.Fatal("trimmed zero is a usable bios reboot timeout")
	}
	if invalidBIOSRebootTimeout(`<domain><os><bios useserial="yes" rebootTimeout="32767"/></os></domain>`) {
		t.Fatal("32767 is a usable bios reboot timeout")
	}
	if !invalidBIOSRebootTimeout(`<domain><os><bios rebootTimeout=""/></os></domain>`) {
		t.Fatal("empty rebootTimeout")
	}
	if !invalidBIOSRebootTimeout(`<domain><os><bios rebootTimeout="maybe"/></os></domain>`) {
		t.Fatal("unknown rebootTimeout")
	}
	if !invalidBIOSRebootTimeout(`<domain><os><bios rebootTimeout="-2"/></os></domain>`) {
		t.Fatal("below -1")
	}
	if !invalidBIOSRebootTimeout(`<domain><os><bios rebootTimeout="32768"/></os></domain>`) {
		t.Fatal("above 32767")
	}
	if !invalidBIOSRebootTimeout(`<domain><os><bios rebootTimeout=" 1000 ms "/></os></domain>`) {
		t.Fatal("unit is not an integer")
	}
	if !invalidBIOSRebootTimeout(`<domain><os><bios rebootTimeout="+10"/></os></domain>`) {
		t.Fatal("explicit plus sign")
	}
	if !invalidBIOSRebootTimeout(`<domain><os><bios rebootTimeout="01"/></os></domain>`) {
		t.Fatal("leading zero")
	}
	if invalidBIOSRebootTimeout(`<domain><os><bios useserial="yes"/></os></domain>`) {
		t.Fatal("missing rebootTimeout attribute")
	}
	if invalidBIOSRebootTimeout(`<domain><os><bios useserial="maybe" rebootTimeout="1000"/></os></domain>`) {
		t.Fatal("serial output switch is not a reboot timeout")
	}
	if invalidBIOSRebootTimeout(`<domain><devices><bios rebootTimeout="maybe"/></devices></domain>`) {
		t.Fatal("bios outside os")
	}
	if invalidBIOSRebootTimeout(`<domain><os><smbios mode="maybe"/></os></domain>`) {
		t.Fatal("smbios mode is not a bios reboot timeout")
	}
	if invalidBIOSRebootTimeout(`<domain><os><type>hvm</type></os></domain>`) {
		t.Fatal("os without bios")
	}
	if invalidBIOSRebootTimeout(`<domain></domain>`) {
		t.Fatal("empty domain")
	}
	if invalidBIOSRebootTimeout(`<domain><os><bios rebootTimeout="-1"></os>`) {
		t.Fatal("unreadable xml")
	}
	if invalidBIOSRebootTimeout("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidBIOSRebootTimeout(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidBIOSRebootTimeout": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidbiosreboottimeout", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 BIOS 重启超时", "bios", "rebootTimeout", "-1 到 32767", "不显示超时", "不改 BIOS", "data-tip", "没有写明 BIOS 串口输出"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, ">maybe<") || strings.Contains(body, "useserial=") || strings.Contains(body, "rebootTimeout=") {
		t.Fatal("notice showed a timeout, switch, or attribute as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidbiosreboottimeout", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "定义读不到") {
		t.Fatal(rendered.String())
	}
}
