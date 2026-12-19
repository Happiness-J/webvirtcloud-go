package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidBIOSSerialOutput(t *testing.T) {
	if invalidBIOSSerialOutput(`<domain><os><bios useserial="yes"/></os></domain>`) {
		t.Fatal("yes is a usable bios serial output switch")
	}
	if invalidBIOSSerialOutput(`<domain><os><bios useserial=" no "/></os></domain>`) {
		t.Fatal("trimmed no is a usable bios serial output switch")
	}
	if invalidBIOSSerialOutput(`<domain><os><bios useserial="Yes"/></os></domain>`) {
		t.Fatal("mixed case yes is a usable bios serial output switch")
	}
	if !invalidBIOSSerialOutput(`<domain><os><bios useserial=""/></os></domain>`) {
		t.Fatal("empty useserial")
	}
	if !invalidBIOSSerialOutput(`<domain><os><bios useserial="maybe"/></os></domain>`) {
		t.Fatal("unknown useserial")
	}
	if !invalidBIOSSerialOutput(`<domain><os><bios useserial=" yes no "/></os></domain>`) {
		t.Fatal("combined value")
	}
	if invalidBIOSSerialOutput(`<domain><os><bios/></os></domain>`) {
		t.Fatal("missing useserial attribute")
	}
	if invalidBIOSSerialOutput(`<domain><os><type>hvm</type></os></domain>`) {
		t.Fatal("omitted bios")
	}
	if invalidBIOSSerialOutput(`<domain><os><smbios mode="maybe"/></os></domain>`) {
		t.Fatal("smbios mode is not a bios serial output switch")
	}
	if invalidBIOSSerialOutput(`<domain><devices><bios useserial="maybe"/></devices></domain>`) {
		t.Fatal("bios outside os")
	}
	if invalidBIOSSerialOutput(`<domain><os><bios rebootTimeout="maybe" useserial="yes"/></os></domain>`) {
		t.Fatal("reboot timeout is not this notice")
	}
	if invalidBIOSSerialOutput(`<domain></domain>`) {
		t.Fatal("no os")
	}
	if invalidBIOSSerialOutput(`<domain><os><bios useserial="yes"></os>`) {
		t.Fatal("unreadable xml")
	}
	if invalidBIOSSerialOutput("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidBIOSSerialOutput(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidBIOSSerialOutput": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidbiosserialoutput", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 BIOS 串口输出", "bios", "useserial", "yes", "no", "不显示开关", "不改 BIOS", "data-tip", "没有写明 SMBIOS 模式"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, ">maybe<") || strings.Contains(body, "useserial=") || strings.Contains(body, "mode=") {
		t.Fatal("notice showed a switch, mode, or attribute as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidbiosserialoutput", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "定义读不到") {
		t.Fatal(rendered.String())
	}
}
