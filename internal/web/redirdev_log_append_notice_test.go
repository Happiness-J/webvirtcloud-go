package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidLogAppend(t *testing.T) {
	if redirdevsWithInvalidLogAppend(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidLogAppend(`<domain><devices><redirdev type="spicevmc" bus="usb"><log file="/var/log/usb.log"></log></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted append was marked")
	}
	empty := redirdevsWithInvalidLogAppend(`<domain><devices><redirdev type="spicevmc" bus="usb"><log file="/var/log/usb.log" append=""></log></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "spicevmc · usb" {
		t.Fatalf("empty append: %+v", empty)
	}
	blank := redirdevsWithInvalidLogAppend(`<domain><devices><redirdev type="tcp"><log append="   "></log></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "tcp" {
		t.Fatalf("blank append: %+v", blank)
	}
	for _, value := range []string{"yes", "ON", "true", "1", "on "} {
		got := redirdevsWithInvalidLogAppend(`<domain><devices><redirdev type="unix" bus="usb"><log file="/var/log/usb.log" append="` + value + `"></log></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "unix · usb" {
			t.Fatalf("invalid append %q was not marked: %+v", value, got)
		}
	}
	for _, value := range []string{"on", "off"} {
		if redirdevsWithInvalidLogAppend(`<domain><devices><redirdev type="spicevmc" bus="usb"><log file="usb.log" append="`+value+`"></log></redirdev></devices></domain>`) != nil {
			t.Fatalf("append %q was marked", value)
		}
	}
	unnamed := redirdevsWithInvalidLogAppend(`<domain><devices><redirdev><log append=""></log></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidLogAppend(`<domain><devices><redirdev type="spicevmc"><log append="on"></log></redirdev><redirdev type="tcp" bus="usb"><log file="/var/log/usb.log"></log></redirdev><redirdev type="unix"><log append="maybe"></log></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid append among devices: %+v", mixed)
	}
	if redirdevsWithInvalidLogAppend(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="tcp"><log append="maybe"></log></serial></devices></domain>`) != nil {
		t.Fatal("filter rule or serial was marked as a redirection device")
	}
	if redirdevsWithInvalidLogAppend("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidLogAppend("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevLogAppend(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevLogAppends": []missingRedirdevLogAppend{{Label: "spicevmc · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevlogappend", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向日志追加", "log", "append", "on", "off", "不改设备", "data-tip", "没有写明 USB 重定向日志", "spicevmc · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevlogappend", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "日志追加已写成 on 或 off，或已省略") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
