package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithoutBus(t *testing.T) {
	if redirdevsWithoutBus(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithoutBus(`<domain><devices><redirdev type="spicevmc"></redirdev></devices></domain>`) {
		t.Fatal("omitted bus was marked")
	}
	if redirdevsWithoutBus(`<domain><devices><redirdev bus="usb" type="tcp"></redirdev></devices></domain>`) {
		t.Fatal("usb bus was marked")
	}
	if redirdevsWithoutBus(`<domain><devices><redirdev bus=" USB " type="spicevmc"></redirdev></devices></domain>`) {
		t.Fatal("padded usb bus was marked")
	}
	if !redirdevsWithoutBus(`<domain><devices><redirdev bus="  " type="spicevmc"></redirdev></devices></domain>`) {
		t.Fatal("blank bus was not marked")
	}
	if !redirdevsWithoutBus(`<domain><devices><redirdev bus="" type="tcp"></redirdev></devices></domain>`) {
		t.Fatal("empty bus was not marked")
	}
	if !redirdevsWithoutBus(`<domain><devices><redirdev bus="pci" type="unix"></redirdev></devices></domain>`) {
		t.Fatal("non-usb bus was not marked")
	}
	if !redirdevsWithoutBus(`<domain><devices><redirdev bus="usb" type="spicevmc"></redirdev><redirdev bus="other" type="tcp"></redirdev></devices></domain>`) {
		t.Fatal("one non-usb bus among usb devices was not marked")
	}
	if redirdevsWithoutBus(`<domain><devices><redirdev bus="usb"></redirdev></devices></domain>`) {
		t.Fatal("usb bus without a type was marked")
	}
	if redirdevsWithoutBus("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithoutBus("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevBus(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevBus": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevbus", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向总线", "bus", "usb", "不改设备", "data-tip", "没有写明 USB 重定向类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevbus", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有 USB 重定向设备，但 bus") {
		t.Fatal("empty data rendered the missing notice")
	}
}
