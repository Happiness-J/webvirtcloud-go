package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidSourceSecLabelModel(t *testing.T) {
	if redirdevsWithInvalidSourceSecLabelModel(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidSourceSecLabelModel(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" append="on"><seclabel labelskip="yes" relabel="yes"></seclabel></source></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted model was marked")
	}
	empty := redirdevsWithInvalidSourceSecLabelModel(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect"><seclabel model=""></seclabel></source></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "tcp · usb" {
		t.Fatalf("empty model: %+v", empty)
	}
	blank := redirdevsWithInvalidSourceSecLabelModel(`<domain><devices><redirdev type="spicevmc"><source><seclabel model="   "></seclabel></source></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "spicevmc" {
		t.Fatalf("blank model: %+v", blank)
	}
	filled := redirdevsWithInvalidSourceSecLabelModel(`<domain><devices><redirdev type="tcp" bus="usb"><source host="spice.example" service="4000"><seclabel model="dac" labelskip="yes" relabel="no"></seclabel></source></redirdev></devices></domain>`)
	if filled != nil {
		t.Fatalf("filled model was marked: %+v", filled)
	}
	if strings.Contains(redirdevLabel("tcp", "usb"), "dac") {
		t.Fatal("label leaked a model")
	}
	unnamed := redirdevsWithInvalidSourceSecLabelModel(`<domain><devices><redirdev><source><seclabel model=""></seclabel></source></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidSourceSecLabelModel(`<domain><devices><redirdev type="tcp"><source><seclabel model="selinux"></seclabel></source></redirdev><redirdev type="spicevmc" bus="usb"><source mode="connect" append="off"></source></redirdev><redirdev type="unix"><source><seclabel model=""></seclabel></source></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one empty model among devices: %+v", mixed)
	}
	if strings.Contains(mixed[0].Label, "selinux") {
		t.Fatal("mixed result leaked a model")
	}
	if redirdevsWithInvalidSourceSecLabelModel(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="unix"><source mode="bind"><seclabel model=""></seclabel></source></serial><disk device="disk"><source file="/images/data.qcow2"></source><target dev="vda"></target><seclabel model=""></seclabel></disk></devices></domain>`) != nil {
		t.Fatal("filter rule, serial, or disk was marked as a redirection device")
	}
	if redirdevsWithInvalidSourceSecLabelModel(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" append="maybe"><seclabel relabel="maybe" labelskip="no"><label>system_u:object_r:svirt_image_t:s0</label></seclabel></source></redirdev></devices></domain>`) != nil {
		t.Fatal("source append or seclabel without model was treated as the model")
	}
	if redirdevsWithInvalidSourceSecLabelModel(`<domain><seclabel model=""></seclabel><devices><redirdev type="tcp" bus="usb"><source mode="connect" append="on"></source></redirdev></devices></domain>`) != nil {
		t.Fatal("domain seclabel was treated as the source seclabel")
	}
	if redirdevsWithInvalidSourceSecLabelModel("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidSourceSecLabelModel("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevSourceSecLabelModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevSourceSecLabelModels": []missingRedirdevSourceSecLabelModel{{Label: "tcp · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourceseclabelmodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向来源安全标签型号", "source", "seclabel", "model", "不显示型号名", "不改设备", "data-tip", "没有写明 USB 重定向来源安全标签跳过", "tcp · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "dac") || strings.Contains(body, "selinux") {
		t.Fatal("rendered notice showed a model")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourceseclabelmodel", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源安全标签型号已填写") {
		t.Fatalf("quiet state: %s", rendered.String())
	}
}
