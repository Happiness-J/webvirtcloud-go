package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidSourceSecLabelLabel(t *testing.T) {
	if redirdevsWithInvalidSourceSecLabelLabel(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidSourceSecLabelLabel(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" append="on"><seclabel model="dac" labelskip="yes" relabel="yes"></seclabel></source></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted label element was marked")
	}
	empty := redirdevsWithInvalidSourceSecLabelLabel(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect"><seclabel><label></label></seclabel></source></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "tcp · usb" {
		t.Fatalf("empty label: %+v", empty)
	}
	blank := redirdevsWithInvalidSourceSecLabelLabel(`<domain><devices><redirdev type="spicevmc"><source><seclabel><label>   </label></seclabel></source></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "spicevmc" {
		t.Fatalf("blank label: %+v", blank)
	}
	filled := redirdevsWithInvalidSourceSecLabelLabel(`<domain><devices><redirdev type="tcp" bus="usb"><source host="spice.example" service="4000"><seclabel model="dac" labelskip="yes" relabel="no"><label>system_u:object_r:svirt_image_t:s0</label></seclabel></source></redirdev></devices></domain>`)
	if filled != nil {
		t.Fatalf("filled label was marked: %+v", filled)
	}
	if strings.Contains(redirdevLabel("tcp", "usb"), "svirt_image_t") {
		t.Fatal("label leaked label text")
	}
	unnamed := redirdevsWithInvalidSourceSecLabelLabel(`<domain><devices><redirdev><source><seclabel><label></label></seclabel></source></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidSourceSecLabelLabel(`<domain><devices><redirdev type="tcp"><source><seclabel><label>system_u:object_r:svirt_image_t:s0</label></seclabel></source></redirdev><redirdev type="spicevmc" bus="usb"><source mode="connect" append="off"></source></redirdev><redirdev type="unix"><source><seclabel><label></label></seclabel></source></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one empty label among devices: %+v", mixed)
	}
	if strings.Contains(mixed[0].Label, "svirt_image_t") || strings.Contains(mixed[0].Label, "system_u") {
		t.Fatal("mixed result leaked label text")
	}
	if redirdevsWithInvalidSourceSecLabelLabel(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="unix"><source mode="bind"><seclabel><label></label></seclabel></source></serial><disk device="disk"><source file="/images/data.qcow2"></source><target dev="vda"></target><seclabel><label></label></seclabel></disk></devices></domain>`) != nil {
		t.Fatal("filter rule, serial, or disk was marked as a redirection device")
	}
	if redirdevsWithInvalidSourceSecLabelLabel(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" append="maybe"><seclabel model="" relabel="maybe" labelskip="no"></seclabel></source></redirdev></devices></domain>`) != nil {
		t.Fatal("source append or seclabel without a label element was treated as the label")
	}
	if redirdevsWithInvalidSourceSecLabelLabel(`<domain><seclabel><label></label></seclabel><devices><redirdev type="tcp" bus="usb"><source mode="connect" append="on"></source></redirdev></devices></domain>`) != nil {
		t.Fatal("domain seclabel was treated as the source seclabel")
	}
	nested := redirdevsWithInvalidSourceSecLabelLabel(`<domain><devices><redirdev type="tcp" bus="usb"><source><seclabel model="selinux"><label>  <nested>secret</nested>  </label></seclabel></source></redirdev></devices></domain>`)
	if nested != nil {
		t.Fatalf("label with nested text was marked: %+v", nested)
	}
	if redirdevsWithInvalidSourceSecLabelLabel("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidSourceSecLabelLabel("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevSourceSecLabelLabel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevSourceSecLabelLabels": []missingRedirdevSourceSecLabelLabel{{Label: "tcp · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourceseclabellabel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向来源安全标签", "source", "seclabel", "label", "不显示标签文本", "不改设备", "data-tip", "没有写明 USB 重定向来源安全标签型号", "tcp · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "svirt_image_t") || strings.Contains(body, "system_u") {
		t.Fatal("rendered notice showed label text")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourceseclabellabel", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源安全标签已填写") {
		t.Fatalf("quiet state: %s", rendered.String())
	}
}
