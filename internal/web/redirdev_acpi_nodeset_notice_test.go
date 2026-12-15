package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidACPINodeSet(t *testing.T) {
	if redirdevsWithInvalidACPINodeSet(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidACPINodeSet(`<domain><devices><redirdev type="spicevmc" bus="usb"><acpi index="0"></acpi></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted acpi nodeset was marked")
	}
	if redirdevsWithInvalidACPINodeSet(`<domain><devices><redirdev type="tcp" bus="usb"><boot order="1" loadparm="OK"></boot></redirdev></devices></domain>`) != nil {
		t.Fatal("redirdev without acpi was marked")
	}
	for _, value := range []string{"0", "1", "0-3", "^2", "0-1,^3", "0,2-4,^8", " 0-1, ^3 "} {
		if redirdevsWithInvalidACPINodeSet(`<domain><devices><redirdev type="unix" bus="usb"><acpi nodeset="`+value+`"></acpi></redirdev></devices></domain>`) != nil {
			t.Fatalf("usable acpi nodeset %q was marked", value)
		}
	}
	empty := redirdevsWithInvalidACPINodeSet(`<domain><devices><redirdev type="spicevmc" bus="usb"><acpi nodeset=""></acpi></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "spicevmc · usb" {
		t.Fatalf("empty nodeset: %+v", empty)
	}
	blank := redirdevsWithInvalidACPINodeSet(`<domain><devices><redirdev type="tcp"><acpi nodeset="   "></acpi></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "tcp" {
		t.Fatalf("blank nodeset: %+v", blank)
	}
	for _, value := range []string{"node", "0-", "-1", "0--1", "^", "0-1,", ",0", "0,^", "0x10", "1a", "0 1"} {
		got := redirdevsWithInvalidACPINodeSet(`<domain><devices><redirdev type="spicevmc" bus="usb"><acpi nodeset="` + value + `"></acpi></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "spicevmc · usb" {
			t.Fatalf("invalid nodeset %q: %+v", value, got)
		}
		if strings.Contains(got[0].Label, value) {
			t.Fatalf("label leaked nodeset %q", value)
		}
	}
	unnamed := redirdevsWithInvalidACPINodeSet(`<domain><devices><redirdev><acpi nodeset=""></acpi></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatalf("unnamed: %+v", unnamed)
	}
	mixed := redirdevsWithInvalidACPINodeSet(`<domain><devices><redirdev type="spicevmc"><acpi index="0" nodeset="0-1"></acpi></redirdev><redirdev type="tcp" bus="usb"><acpi index="1"></acpi></redirdev><redirdev type="unix"><acpi nodeset="bad"></acpi></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid nodeset among devices: %+v", mixed)
	}
	if strings.Contains(mixed[0].Label, "bad") {
		t.Fatal("mixed result leaked nodeset")
	}
	if redirdevsWithInvalidACPINodeSet(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><hostdev mode="subsystem" type="usb"><acpi nodeset=""></acpi></hostdev></devices></domain>`) != nil {
		t.Fatal("hostdev acpi nodeset was marked as a redirection device")
	}
	if redirdevsWithInvalidACPINodeSet(`<domain><devices><redirdev type="tcp" bus="usb"><source><seclabel nodeset=""></seclabel></source></redirdev></devices></domain>`) != nil {
		t.Fatal("nested nodeset was treated as the acpi nodeset")
	}
	if redirdevsWithInvalidACPINodeSet(`<domain><devices><redirdev type="tcp" bus="usb"><address type="usb" nodeset=""></address></redirdev></devices></domain>`) != nil {
		t.Fatal("address nodeset was treated as the acpi nodeset")
	}
	if redirdevsWithInvalidACPINodeSet(`<domain><numatune><memory mode="strict" nodeset="bad"/></numatune><devices><redirdev type="tcp" bus="usb"><acpi index="0"></acpi></redirdev></devices></domain>`) != nil {
		t.Fatal("numatune nodeset was treated as the acpi nodeset")
	}
	if redirdevsWithInvalidACPINodeSet("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if redirdevsWithInvalidACPINodeSet("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevACPINodeSet(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevACPINodeSets": []missingRedirdevACPINodeSet{{Label: "spicevmc · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevacpinodeset", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向 ACPI 节点集", "acpi nodeset", "排除项", "不改设备", "不显示节点集", "data-tip", "没有写明 USB 重定向 ACPI 序号", "spicevmc · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "bad") || strings.Contains(body, "0-1") {
		t.Fatal("rendered notice showed a nodeset")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevacpinodeset", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "ACPI 节点集已写明或已省略") {
		t.Fatalf("quiet state: %s", rendered.String())
	}
}
