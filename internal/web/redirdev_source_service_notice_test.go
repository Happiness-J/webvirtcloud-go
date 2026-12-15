package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidSourceService(t *testing.T) {
	if redirdevsWithInvalidSourceService(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidSourceService(`<domain><devices><redirdev type="tcp" bus="usb"><source host="usb-host"></source></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted source service was marked")
	}
	if redirdevsWithInvalidSourceService(`<domain><devices><redirdev type="unix" bus="usb"><source mode="bind" host="usb-host"></source></redirdev></devices></domain>`) != nil {
		t.Fatal("source without a service attribute was marked")
	}
	empty := redirdevsWithInvalidSourceService(`<domain><devices><redirdev type="tcp" bus="usb"><source service=""></source></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "tcp · usb" {
		t.Fatalf("empty source service: %+v", empty)
	}
	blank := redirdevsWithInvalidSourceService(`<domain><devices><redirdev type="tcp"><source service="   "></source></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "tcp" {
		t.Fatalf("blank source service: %+v", blank)
	}
	for _, value := range []string{"0", "65536", "-1", "4000 ", " 4000", "4_000", "tcp", "+4000"} {
		got := redirdevsWithInvalidSourceService(`<domain><devices><redirdev type="unix" bus="usb"><source service="` + value + `"></source></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "unix · usb" {
			t.Fatalf("invalid source service %q was not marked: %+v", value, got)
		}
		if strings.Contains(got[0].Label, value) {
			t.Fatal("source service was shown")
		}
	}
	for _, value := range []string{"1", "4000", "65535"} {
		if redirdevsWithInvalidSourceService(`<domain><devices><redirdev type="tcp" bus="usb"><source host="usb-host" path="/var/run/usb.sock" service="`+value+`"></source></redirdev></devices></domain>`) != nil {
			t.Fatalf("valid source service %q was marked", value)
		}
	}
	unnamed := redirdevsWithInvalidSourceService(`<domain><devices><redirdev><source service=""></source></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidSourceService(`<domain><devices><redirdev type="spicevmc"><source service="4000"></source></redirdev><redirdev type="tcp" bus="usb"></redirdev><redirdev type="unix"><source service="0"></source></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid source service among devices: %+v", mixed)
	}
	if redirdevsWithInvalidSourceService(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="tcp"><source service=""></source></serial></devices></domain>`) != nil {
		t.Fatal("filter rule or serial was marked as a redirection device")
	}
	if redirdevsWithInvalidSourceService("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidSourceService("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevSourceService(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevSourceServices": []missingRedirdevSourceService{{Label: "tcp · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourceservice", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向来源端口", "source", "service", "1 到 65535", "不改设备", "data-tip", "没有写明 USB 重定向来源主机", "tcp · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "4000") {
		t.Fatal("rendered notice showed a port")
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourceservice", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源端口已是 1 到 65535 或已省略") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
