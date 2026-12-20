package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidSourceChannel(t *testing.T) {
	if redirdevsWithInvalidSourceChannel(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidSourceChannel(`<domain><devices><redirdev type="spicevmc" bus="usb"><source service="4000"></source></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted source channel was marked")
	}
	if redirdevsWithInvalidSourceChannel(`<domain><devices><redirdev type="unix" bus="usb"><source mode="bind" service="4000"></source></redirdev></devices></domain>`) != nil {
		t.Fatal("source without a channel attribute was marked")
	}
	empty := redirdevsWithInvalidSourceChannel(`<domain><devices><redirdev type="tcp" bus="usb"><source channel=""></source></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "tcp · usb" {
		t.Fatalf("empty source channel: %+v", empty)
	}
	blank := redirdevsWithInvalidSourceChannel(`<domain><devices><redirdev type="tcp"><source channel="   "></source></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "tcp" {
		t.Fatalf("blank source channel: %+v", blank)
	}
	if strings.Contains(blank[0].Label, "   ") {
		t.Fatal("source channel was shown")
	}
	filled := redirdevsWithInvalidSourceChannel(`<domain><devices><redirdev type="spicevmc" bus="usb"><source path="/var/run/usb.sock" host="usb-host" service="4000" channel="spice-channel"></source></redirdev></devices></domain>`)
	if filled != nil {
		t.Fatalf("filled source channel was marked: %+v", filled)
	}
	if strings.Contains(redirdevLabel("tcp", "usb"), "spice-channel") {
		t.Fatal("label leaked a channel")
	}
	unnamed := redirdevsWithInvalidSourceChannel(`<domain><devices><redirdev><source channel=""></source></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidSourceChannel(`<domain><devices><redirdev type="spicevmc"><source channel="spice-channel"></source></redirdev><redirdev type="tcp" bus="usb"></redirdev><redirdev type="unix"><source channel=""></source></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one empty source channel among devices: %+v", mixed)
	}
	if redirdevsWithInvalidSourceChannel(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="spicevmc"><source channel=""></source></serial></devices></domain>`) != nil {
		t.Fatal("filter rule or serial was marked as a redirection device")
	}
	if redirdevsWithInvalidSourceChannel("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidSourceChannel("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevSourceChannel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevSourceChannels": []missingRedirdevSourceChannel{{Label: "tcp · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourcechannel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向来源通道", "source", "channel", "不显示通道名", "不改设备", "data-tip", "没有写明 USB 重定向来源端口", "tcp · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "spice-channel") {
		t.Fatal("rendered notice showed a channel")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourcechannel", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源通道已填写或已省略") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
