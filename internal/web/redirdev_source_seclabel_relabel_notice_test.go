package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidSourceSecLabelRelabel(t *testing.T) {
	if redirdevsWithInvalidSourceSecLabelRelabel(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidSourceSecLabelRelabel(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" append="on"><seclabel model="dac"></seclabel></source></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted relabel was marked")
	}
	empty := redirdevsWithInvalidSourceSecLabelRelabel(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect"><seclabel relabel=""></seclabel></source></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "tcp · usb" {
		t.Fatalf("empty relabel: %+v", empty)
	}
	blank := redirdevsWithInvalidSourceSecLabelRelabel(`<domain><devices><redirdev type="spicevmc"><source><seclabel relabel="   "></seclabel></source></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "spicevmc" {
		t.Fatalf("blank relabel: %+v", blank)
	}
	for _, value := range []string{"on", "off", "YES", "true", "maybe"} {
		got := redirdevsWithInvalidSourceSecLabelRelabel(`<domain><devices><redirdev type="tcp" bus="usb"><source host="spice.example" service="4000"><seclabel relabel="` + value + `"></seclabel></source></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "tcp · usb" {
			t.Fatalf("invalid relabel %q was not marked: %+v", value, got)
		}
	}
	for _, value := range []string{"yes", "no"} {
		if redirdevsWithInvalidSourceSecLabelRelabel(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="bind" append="on"><seclabel relabel="`+value+`"></seclabel></source></redirdev></devices></domain>`) != nil {
			t.Fatalf("relabel %q was marked", value)
		}
	}
	unnamed := redirdevsWithInvalidSourceSecLabelRelabel(`<domain><devices><redirdev><source><seclabel relabel=""></seclabel></source></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidSourceSecLabelRelabel(`<domain><devices><redirdev type="tcp"><source><seclabel relabel="yes"></seclabel></source></redirdev><redirdev type="spicevmc" bus="usb"><source mode="connect" append="off"></source></redirdev><redirdev type="unix"><source><seclabel relabel="maybe"></seclabel></source></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid relabel among devices: %+v", mixed)
	}
	if redirdevsWithInvalidSourceSecLabelRelabel(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="unix"><source mode="bind"><seclabel relabel="maybe"></seclabel></source></serial><disk device="disk"><source file="/images/data.qcow2"></source><target dev="vda"></target><seclabel relabel=""></seclabel></disk></devices></domain>`) != nil {
		t.Fatal("filter rule, serial, or disk was marked as a redirection device")
	}
	if redirdevsWithInvalidSourceSecLabelRelabel(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" append="maybe"><seclabel model="dac"><label>system_u:object_r:svirt_image_t:s0</label></seclabel></source></redirdev></devices></domain>`) != nil {
		t.Fatal("source append or seclabel without relabel was treated as the relabel")
	}
	if redirdevsWithInvalidSourceSecLabelRelabel(`<domain><seclabel relabel="maybe"></seclabel><devices><redirdev type="tcp" bus="usb"><source mode="connect" append="on"></source></redirdev></devices></domain>`) != nil {
		t.Fatal("domain seclabel was treated as the source seclabel")
	}
	if redirdevsWithInvalidSourceSecLabelRelabel("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidSourceSecLabelRelabel("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevSourceSecLabelRelabel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevSourceSecLabelRelabels": []missingRedirdevSourceSecLabelRelabel{{Label: "tcp · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourceseclabelrelabel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向来源安全标签重标", "source", "seclabel", "relabel", "yes", "no", "不改设备", "data-tip", "没有写明 USB 重定向来源追加", "tcp · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourceseclabelrelabel", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源安全标签重标已写成 yes 或 no") {
		t.Fatalf("quiet state: %s", rendered.String())
	}
}
