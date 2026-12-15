package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidSourceSecLabelSkip(t *testing.T) {
	if redirdevsWithInvalidSourceSecLabelSkip(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidSourceSecLabelSkip(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" append="on"><seclabel model="dac" relabel="yes"></seclabel></source></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted labelskip was marked")
	}
	empty := redirdevsWithInvalidSourceSecLabelSkip(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect"><seclabel labelskip=""></seclabel></source></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "tcp · usb" {
		t.Fatalf("empty labelskip: %+v", empty)
	}
	blank := redirdevsWithInvalidSourceSecLabelSkip(`<domain><devices><redirdev type="spicevmc"><source><seclabel labelskip="   "></seclabel></source></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "spicevmc" {
		t.Fatalf("blank labelskip: %+v", blank)
	}
	for _, value := range []string{"no", "on", "off", "YES", "true", "maybe"} {
		got := redirdevsWithInvalidSourceSecLabelSkip(`<domain><devices><redirdev type="tcp" bus="usb"><source host="spice.example" service="4000"><seclabel labelskip="` + value + `"></seclabel></source></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "tcp · usb" {
			t.Fatalf("invalid labelskip %q was not marked: %+v", value, got)
		}
	}
	if redirdevsWithInvalidSourceSecLabelSkip(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="bind" append="on"><seclabel relabel="no" labelskip="yes"></seclabel></source></redirdev></devices></domain>`) != nil {
		t.Fatal("labelskip yes was marked")
	}
	unnamed := redirdevsWithInvalidSourceSecLabelSkip(`<domain><devices><redirdev><source><seclabel labelskip=""></seclabel></source></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidSourceSecLabelSkip(`<domain><devices><redirdev type="tcp"><source><seclabel labelskip="yes"></seclabel></source></redirdev><redirdev type="spicevmc" bus="usb"><source mode="connect" append="off"></source></redirdev><redirdev type="unix"><source><seclabel labelskip="no"></seclabel></source></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid labelskip among devices: %+v", mixed)
	}
	if redirdevsWithInvalidSourceSecLabelSkip(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="unix"><source mode="bind"><seclabel labelskip="no"></seclabel></source></serial><disk device="disk"><source file="/images/data.qcow2"></source><target dev="vda"></target><seclabel labelskip=""></seclabel></disk></devices></domain>`) != nil {
		t.Fatal("filter rule, serial, or disk was marked as a redirection device")
	}
	if redirdevsWithInvalidSourceSecLabelSkip(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" append="maybe"><seclabel relabel="maybe" model="dac"><label>system_u:object_r:svirt_image_t:s0</label></seclabel></source></redirdev></devices></domain>`) != nil {
		t.Fatal("source append or seclabel without labelskip was treated as the skip")
	}
	if redirdevsWithInvalidSourceSecLabelSkip(`<domain><seclabel labelskip="no"></seclabel><devices><redirdev type="tcp" bus="usb"><source mode="connect" append="on"></source></redirdev></devices></domain>`) != nil {
		t.Fatal("domain seclabel was treated as the source seclabel")
	}
	if redirdevsWithInvalidSourceSecLabelSkip("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidSourceSecLabelSkip("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevSourceSecLabelSkip(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevSourceSecLabelSkips": []missingRedirdevSourceSecLabelSkip{{Label: "tcp · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourceseclabelskip", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向来源安全标签跳过", "source", "seclabel", "labelskip", "yes", "不改设备", "data-tip", "没有写明 USB 重定向来源安全标签重标", "tcp · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourceseclabelskip", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源安全标签跳过已写成 yes") {
		t.Fatalf("quiet state: %s", rendered.String())
	}
}
