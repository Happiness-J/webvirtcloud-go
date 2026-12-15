package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidSourceReconnect(t *testing.T) {
	if redirdevsWithInvalidSourceReconnect(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidSourceReconnect(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" host="spice.example" service="4000" slave="0"></source></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted reconnect was marked")
	}
	empty := redirdevsWithInvalidSourceReconnect(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect"><reconnect enabled="" timeout="10"></reconnect></source></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "tcp · usb" {
		t.Fatalf("empty enabled: %+v", empty)
	}
	blank := redirdevsWithInvalidSourceReconnect(`<domain><devices><redirdev type="spicevmc"><source><reconnect enabled="   "></reconnect></source></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "spicevmc" {
		t.Fatalf("blank enabled: %+v", blank)
	}
	missing := redirdevsWithInvalidSourceReconnect(`<domain><devices><redirdev type="tcp" bus="usb"><source><reconnect timeout="5"></reconnect></source></redirdev></devices></domain>`)
	if len(missing) != 1 || missing[0].Label != "tcp · usb" {
		t.Fatalf("missing enabled: %+v", missing)
	}
	for _, value := range []string{"on", "off", "YES", "true", "maybe"} {
		got := redirdevsWithInvalidSourceReconnect(`<domain><devices><redirdev type="tcp" bus="usb"><source host="spice.example" service="4000"><reconnect enabled="` + value + `"></reconnect></source></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "tcp · usb" {
			t.Fatalf("invalid enabled %q was not marked: %+v", value, got)
		}
	}
	for _, value := range []string{"yes", "no"} {
		if redirdevsWithInvalidSourceReconnect(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="bind"><reconnect enabled="`+value+`" timeout="0"></reconnect></source></redirdev></devices></domain>`) != nil {
			t.Fatalf("enabled %q was marked", value)
		}
	}
	unnamed := redirdevsWithInvalidSourceReconnect(`<domain><devices><redirdev><source><reconnect enabled=""></reconnect></source></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidSourceReconnect(`<domain><devices><redirdev type="tcp"><source><reconnect enabled="yes"></reconnect></source></redirdev><redirdev type="spicevmc" bus="usb"><source mode="connect" slave="1"></source></redirdev><redirdev type="unix"><source><reconnect enabled="maybe"></reconnect></source></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid reconnect among devices: %+v", mixed)
	}
	if redirdevsWithInvalidSourceReconnect(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="tcp"><source><reconnect enabled=""></reconnect></source></serial></devices></domain>`) != nil {
		t.Fatal("filter rule or serial was marked as a redirection device")
	}
	if redirdevsWithInvalidSourceReconnect(`<domain><devices><redirdev type="tcp" bus="usb"><source slave="maybe" tls="yes"></source><reconnect enabled=""></reconnect></redirdev></devices></domain>`) != nil {
		t.Fatal("source slave or sibling reconnect was treated as the source reconnect")
	}
	if redirdevsWithInvalidSourceReconnect("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidSourceReconnect("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevSourceReconnect(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevSourceReconnects": []missingRedirdevSourceReconnect{{Label: "tcp · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourcereconnect", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向来源重连", "source", "reconnect", "enabled", "yes", "no", "不改设备", "data-tip", "没有写明 USB 重定向来源从端", "tcp · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourcereconnect", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源重连的 enabled 已写成 yes 或 no，或已省略 reconnect") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
