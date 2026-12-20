package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidACPIIndex(t *testing.T) {
	if redirdevsWithInvalidACPIIndex(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidACPIIndex(`<domain><devices><redirdev type="spicevmc" bus="usb"><boot order="1" loadparm="OK"></boot></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted acpi index was marked")
	}
	if redirdevsWithInvalidACPIIndex(`<domain><devices><redirdev type="tcp" bus="usb"><acpi nodeset="0-1"></acpi></redirdev></devices></domain>`) != nil {
		t.Fatal("acpi without index was marked")
	}
	for _, value := range []string{"0", "1", "128", " 2 "} {
		if redirdevsWithInvalidACPIIndex(`<domain><devices><redirdev type="unix" bus="usb"><acpi index="`+value+`"></acpi></redirdev></devices></domain>`) != nil {
			t.Fatalf("usable acpi index %q was marked", value)
		}
	}
	empty := redirdevsWithInvalidACPIIndex(`<domain><devices><redirdev type="spicevmc" bus="usb"><acpi index=""></acpi></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "spicevmc · usb" {
		t.Fatalf("empty index: %+v", empty)
	}
	blank := redirdevsWithInvalidACPIIndex(`<domain><devices><redirdev type="tcp"><acpi index="   "></acpi></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "tcp" {
		t.Fatalf("blank index: %+v", blank)
	}
	for _, value := range []string{"+1", "-1", "1.5", "0x10", "1a"} {
		got := redirdevsWithInvalidACPIIndex(`<domain><devices><redirdev type="spicevmc" bus="usb"><acpi index="` + value + `"></acpi></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "spicevmc · usb" {
			t.Fatalf("invalid index %q: %+v", value, got)
		}
		if strings.Contains(got[0].Label, value) {
			t.Fatalf("label leaked index %q", value)
		}
	}
	unnamed := redirdevsWithInvalidACPIIndex(`<domain><devices><redirdev><acpi index=""></acpi></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("unnamed: %+v", unnamed)
	}
	mixed := redirdevsWithInvalidACPIIndex(`<domain><devices><redirdev type="spicevmc"><acpi index="0"></acpi></redirdev><redirdev type="tcp" bus="usb"><boot loadparm="OK"></boot></redirdev><redirdev type="unix"><acpi index="no"></acpi></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid index among devices: %+v", mixed)
	}
	if strings.Contains(mixed[0].Label, "no") {
		t.Fatal("mixed result leaked index")
	}
	if redirdevsWithInvalidACPIIndex(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><hostdev mode="subsystem" type="usb"><acpi index=""></acpi></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev acpi index was marked as a redirection device")
	}
	if redirdevsWithInvalidACPIIndex(`<domain><devices><redirdev type="tcp" bus="usb"><source><seclabel index=""></seclabel></source></redirdev></devices></domain>`) != nil {
		t.Fatal("nested index was treated as the acpi index")
	}
	if redirdevsWithInvalidACPIIndex(`<domain><devices><redirdev type="tcp" bus="usb"><address type="usb" index=""></address></redirdev></devices></domain>`) != nil {
		t.Fatal("address index was treated as the acpi index")
	}
	if redirdevsWithInvalidACPIIndex("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if redirdevsWithInvalidACPIIndex("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevACPIIndex(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevACPIIndexes": []missingRedirdevACPIIndex{{Label: "spicevmc · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevacpiindex", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向 ACPI 序号", "acpi index", "非负整数", "不改设备", "data-tip", "没有写明 USB 重定向启动参数", "spicevmc · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "no") || strings.Contains(body, "-1") {
		t.Fatal("rendered notice showed an index")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevacpiindex", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "ACPI 序号已写明或已省略") {
		t.Fatalf("quiet state: %s", rendered.String())
	}
}
