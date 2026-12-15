package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidSourcePath(t *testing.T) {
	if redirdevsWithInvalidSourcePath(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidSourcePath(`<domain><devices><redirdev type="spicevmc" bus="usb"><log file="/var/log/usb.log"></log></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted source path was marked")
	}
	if redirdevsWithInvalidSourcePath(`<domain><devices><redirdev type="unix" bus="usb"><source mode="bind"></source></redirdev></devices></domain>`) != nil {
		t.Fatal("source without a path attribute was marked")
	}
	empty := redirdevsWithInvalidSourcePath(`<domain><devices><redirdev type="spicevmc" bus="usb"><source path=""></source></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "spicevmc · usb" {
		t.Fatalf("empty source path: %+v", empty)
	}
	blank := redirdevsWithInvalidSourcePath(`<domain><devices><redirdev type="tcp"><source path="   "></source></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "tcp" {
		t.Fatalf("blank source path: %+v", blank)
	}
	for _, value := range []string{"usb.sock", "var/run/usb.sock", " /var/run/usb.sock", "C:/usb.sock"} {
		got := redirdevsWithInvalidSourcePath(`<domain><devices><redirdev type="unix" bus="usb"><source path="` + value + `"></source></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "unix · usb" {
			t.Fatalf("invalid source path %q was not marked: %+v", value, got)
		}
		if strings.Contains(got[0].Label, "usb.sock") {
			t.Fatal("source path was shown")
		}
	}
	for _, value := range []string{"/var/run/usb.sock", "/tmp/usb.sock"} {
		if redirdevsWithInvalidSourcePath(`<domain><devices><redirdev type="spicevmc" bus="usb"><log file="/var/log/usb.log"></log><source mode="bind" path="`+value+`"></source></redirdev></devices></domain>`) != nil {
			t.Fatalf("absolute source path %q was marked", value)
		}
	}
	unnamed := redirdevsWithInvalidSourcePath(`<domain><devices><redirdev><source path=""></source></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidSourcePath(`<domain><devices><redirdev type="spicevmc"><source path="/var/run/usb.sock"></source></redirdev><redirdev type="tcp" bus="usb"></redirdev><redirdev type="unix"><source path="usb.sock"></source></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid source path among devices: %+v", mixed)
	}
	if redirdevsWithInvalidSourcePath(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="unix"><source path="serial.sock"></source></serial></devices></domain>`) != nil {
		t.Fatal("filter rule or serial was marked as a redirection device")
	}
	if redirdevsWithInvalidSourcePath("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidSourcePath("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevSourcePath(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevSourcePaths": []missingRedirdevSourcePath{{Label: "spicevmc · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourcepath", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向来源路径", "source", "path", "绝对路径", "不显示路径", "不改设备", "data-tip", "没有写明 USB 重定向日志", "spicevmc · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "/var/run") {
		t.Fatal("rendered notice showed a path")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourcepath", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源路径已写成绝对路径或已省略") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
