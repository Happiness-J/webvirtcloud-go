package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidSourceHost(t *testing.T) {
	if redirdevsWithInvalidSourceHost(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidSourceHost(`<domain><devices><redirdev type="spicevmc" bus="usb"><source path="/var/run/usb.sock"></source></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted source host was marked")
	}
	if redirdevsWithInvalidSourceHost(`<domain><devices><redirdev type="unix" bus="usb"><source mode="bind" path="/var/run/usb.sock"></source></redirdev></devices></domain>`) != nil {
		t.Fatal("source without a host attribute was marked")
	}
	empty := redirdevsWithInvalidSourceHost(`<domain><devices><redirdev type="tcp" bus="usb"><source host=""></source></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "tcp · usb" {
		t.Fatalf("empty source host: %+v", empty)
	}
	blank := redirdevsWithInvalidSourceHost(`<domain><devices><redirdev type="tcp"><source host="   "></source></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "tcp" {
		t.Fatalf("blank source host: %+v", blank)
	}
	if strings.Contains(blank[0].Label, "   ") {
		t.Fatal("source host was shown")
	}
	filled := redirdevsWithInvalidSourceHost(`<domain><devices><redirdev type="tcp" bus="usb"><source path="/var/run/usb.sock" host="usb-host" service="4000"></source></redirdev></devices></domain>`)
	if filled != nil {
		t.Fatalf("filled source host was marked: %+v", filled)
	}
	if strings.Contains(redirdevLabel("tcp", "usb"), "usb-host") {
		t.Fatal("label leaked a host")
	}
	unnamed := redirdevsWithInvalidSourceHost(`<domain><devices><redirdev><source host=""></source></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidSourceHost(`<domain><devices><redirdev type="spicevmc"><source host="usb-host"></source></redirdev><redirdev type="tcp" bus="usb"></redirdev><redirdev type="unix"><source host=""></source></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one empty source host among devices: %+v", mixed)
	}
	if redirdevsWithInvalidSourceHost(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="tcp"><source host=""></source></serial></devices></domain>`) != nil {
		t.Fatal("filter rule or serial was marked as a redirection device")
	}
	if redirdevsWithInvalidSourceHost("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidSourceHost("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevSourceHost(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevSourceHosts": []missingRedirdevSourceHost{{Label: "tcp · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourcehost", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向来源主机", "source", "host", "不显示主机", "不改设备", "data-tip", "没有写明 USB 重定向来源路径", "tcp · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "usb-host") {
		t.Fatal("rendered notice showed a host")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourcehost", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源主机已填写或已省略") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
