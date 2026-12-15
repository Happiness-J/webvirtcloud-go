package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidLog(t *testing.T) {
	if redirdevsWithInvalidLog(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidLog(`<domain><devices><redirdev type="spicevmc" bus="usb"><protocol type="raw"></protocol></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted log was marked")
	}
	empty := redirdevsWithInvalidLog(`<domain><devices><redirdev type="spicevmc" bus="usb"><log file=""></log></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "spicevmc · usb" {
		t.Fatalf("empty log file: %+v", empty)
	}
	blank := redirdevsWithInvalidLog(`<domain><devices><redirdev type="tcp"><log></log></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "tcp" {
		t.Fatalf("missing log file: %+v", blank)
	}
	for _, value := range []string{"usb.log", "var/log/usb.log", " /var/log/usb.log", "C:/usb.log"} {
		got := redirdevsWithInvalidLog(`<domain><devices><redirdev type="unix" bus="usb"><log file="` + value + `"></log></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "unix · usb" {
			t.Fatalf("invalid log %q was not marked: %+v", value, got)
		}
	}
	for _, value := range []string{"/var/log/usb.log", "/tmp/usb.log"} {
		if redirdevsWithInvalidLog(`<domain><devices><redirdev type="spicevmc" bus="usb"><protocol type="raw"></protocol><log file="`+value+`" append="on"></log></redirdev></devices></domain>`) != nil {
			t.Fatalf("absolute log %q was marked", value)
		}
	}
	unnamed := redirdevsWithInvalidLog(`<domain><devices><redirdev><log file=""></log></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidLog(`<domain><devices><redirdev type="spicevmc"><log file="/var/log/usb.log"></log></redirdev><redirdev type="tcp" bus="usb"></redirdev><redirdev type="unix"><log file="usb.log"></log></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid log among devices: %+v", mixed)
	}
	if strings.Contains(mixed[0].Label, "usb.log") {
		t.Fatal("log path was shown")
	}
	if redirdevsWithInvalidLog(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="tcp"><log file="serial.log"></log></serial></devices></domain>`) != nil {
		t.Fatal("filter rule or serial was marked as a redirection device")
	}
	if redirdevsWithInvalidLog("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidLog("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevLog(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevLogs": []missingRedirdevLog{{Label: "spicevmc · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevlog", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向日志", "log", "file", "绝对路径", "不显示路径", "不改设备", "data-tip", "没有写明 USB 重定向协议", "spicevmc · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "/var/log") {
		t.Fatal("rendered notice showed a path")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevlog", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "日志已写成绝对路径或已省略") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
