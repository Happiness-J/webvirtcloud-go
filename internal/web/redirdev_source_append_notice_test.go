package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidSourceAppend(t *testing.T) {
	if redirdevsWithInvalidSourceAppend(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidSourceAppend(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" host="spice.example" service="4000"><reconnect enabled="yes" timeout="0"></reconnect></source></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted source append was marked")
	}
	empty := redirdevsWithInvalidSourceAppend(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" append=""></source></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "tcp · usb" {
		t.Fatalf("empty append: %+v", empty)
	}
	blank := redirdevsWithInvalidSourceAppend(`<domain><devices><redirdev type="spicevmc"><source append="   "></source></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "spicevmc" {
		t.Fatalf("blank append: %+v", blank)
	}
	for _, value := range []string{"yes", "no", "ON", "true", "maybe"} {
		got := redirdevsWithInvalidSourceAppend(`<domain><devices><redirdev type="tcp" bus="usb"><source host="spice.example" service="4000" append="` + value + `"></source></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "tcp · usb" {
			t.Fatalf("invalid append %q was not marked: %+v", value, got)
		}
	}
	for _, value := range []string{"on", "off"} {
		if redirdevsWithInvalidSourceAppend(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="bind" append="`+value+`"></source></redirdev></devices></domain>`) != nil {
			t.Fatalf("append %q was marked", value)
		}
	}
	unnamed := redirdevsWithInvalidSourceAppend(`<domain><devices><redirdev><source append=""></source></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidSourceAppend(`<domain><devices><redirdev type="tcp"><source append="on"></source></redirdev><redirdev type="spicevmc" bus="usb"><source mode="connect"></source></redirdev><redirdev type="unix"><source append="maybe"></source></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid append among devices: %+v", mixed)
	}
	if redirdevsWithInvalidSourceAppend(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="file"><source path="/tmp/serial.log" append="maybe"></source></serial></devices></domain>`) != nil {
		t.Fatal("filter rule or serial was marked as a redirection device")
	}
	if redirdevsWithInvalidSourceAppend(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect"><reconnect timeout="maybe"></reconnect></source><log file="/tmp/redir.log" append="maybe"></log></redirdev></devices></domain>`) != nil {
		t.Fatal("reconnect timeout or log append was treated as the source append")
	}
	if redirdevsWithInvalidSourceAppend("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidSourceAppend("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevSourceAppend(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevSourceAppends": []missingRedirdevSourceAppend{{Label: "tcp · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourceappend", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向来源追加", "source", "append", "on", "off", "不改设备", "data-tip", "没有写明 USB 重定向来源重连等待", "tcp · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourceappend", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源追加已写成 on 或 off") {
		t.Fatalf("quiet state: %s", rendered.String())
	}
}
