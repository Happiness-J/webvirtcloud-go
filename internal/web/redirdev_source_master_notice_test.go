package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidSourceMaster(t *testing.T) {
	if redirdevsWithInvalidSourceMaster(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidSourceMaster(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" host="spice.example" service="4000" tls="yes"></source></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted master was marked")
	}
	empty := redirdevsWithInvalidSourceMaster(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" master=""></source></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "tcp · usb" {
		t.Fatalf("empty master: %+v", empty)
	}
	blank := redirdevsWithInvalidSourceMaster(`<domain><devices><redirdev type="spicevmc"><source master="   "></source></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "spicevmc" {
		t.Fatalf("blank master: %+v", blank)
	}
	for _, value := range []string{"-1", "1.5", "one", "01a", "+2"} {
		got := redirdevsWithInvalidSourceMaster(`<domain><devices><redirdev type="tcp" bus="usb"><source host="spice.example" service="4000" master="` + value + `"></source></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "tcp · usb" {
			t.Fatalf("invalid master %q was not marked: %+v", value, got)
		}
	}
	for _, value := range []string{"0", "1", "12", " 3 "} {
		if redirdevsWithInvalidSourceMaster(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="bind" master="`+value+`"></source></redirdev></devices></domain>`) != nil {
			t.Fatalf("master %q was marked", value)
		}
	}
	unnamed := redirdevsWithInvalidSourceMaster(`<domain><devices><redirdev><source master=""></source></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidSourceMaster(`<domain><devices><redirdev type="tcp"><source master="0"></source></redirdev><redirdev type="spicevmc" bus="usb"><source mode="connect" tls="yes"></source></redirdev><redirdev type="unix"><source master="maybe"></source></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid master among devices: %+v", mixed)
	}
	if redirdevsWithInvalidSourceMaster(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="tcp"><source master=""></source></serial></devices></domain>`) != nil {
		t.Fatal("filter rule or serial was marked as a redirection device")
	}
	if redirdevsWithInvalidSourceMaster(`<domain><devices><redirdev type="tcp" bus="usb"><source tls="maybe"></source><master>no</master></redirdev></devices></domain>`) != nil {
		t.Fatal("tls switch or nested master was treated as the source master")
	}
	if redirdevsWithInvalidSourceMaster("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidSourceMaster("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevSourceMaster(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevSourceMasters": []missingRedirdevSourceMaster{{Label: "tcp · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourcemaster", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向来源主端", "source", "master", "非负整数", "不改设备", "data-tip", "没有写明 USB 重定向来源 TLS", "tcp · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourcemaster", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源主端已写成非负整数，或已省略") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
