package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithInvalidSourceSlave(t *testing.T) {
	if redirdevsWithInvalidSourceSlave(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a redirection device was marked")
	}
	if redirdevsWithInvalidSourceSlave(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" host="spice.example" service="4000" tls="yes"></source></redirdev></devices></domain>`) != nil {
		t.Fatal("omitted slave was marked")
	}
	empty := redirdevsWithInvalidSourceSlave(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="connect" slave=""></source></redirdev></devices></domain>`)
	if len(empty) != 1 || empty[0].Label != "tcp · usb" {
		t.Fatalf("empty slave: %+v", empty)
	}
	blank := redirdevsWithInvalidSourceSlave(`<domain><devices><redirdev type="spicevmc"><source slave="   "></source></redirdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Label != "spicevmc" {
		t.Fatalf("blank slave: %+v", blank)
	}
	for _, value := range []string{"-1", "1.5", "one", "01a", "+2"} {
		got := redirdevsWithInvalidSourceSlave(`<domain><devices><redirdev type="tcp" bus="usb"><source host="spice.example" service="4000" slave="` + value + `"></source></redirdev></devices></domain>`)
		if len(got) != 1 || got[0].Label != "tcp · usb" {
			t.Fatalf("invalid slave %q was not marked: %+v", value, got)
		}
	}
	for _, value := range []string{"0", "1", "12", " 3 "} {
		if redirdevsWithInvalidSourceSlave(`<domain><devices><redirdev type="tcp" bus="usb"><source mode="bind" slave="`+value+`"></source></redirdev></devices></domain>`) != nil {
			t.Fatalf("slave %q was marked", value)
		}
	}
	unnamed := redirdevsWithInvalidSourceSlave(`<domain><devices><redirdev><source slave=""></source></redirdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Label != "" {
		t.Fatal("redirdev without a type was not marked")
	}
	mixed := redirdevsWithInvalidSourceSlave(`<domain><devices><redirdev type="tcp"><source slave="0"></source></redirdev><redirdev type="spicevmc" bus="usb"><source mode="connect" tls="yes"></source></redirdev><redirdev type="unix"><source slave="maybe"></source></redirdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Label != "unix" {
		t.Fatalf("one invalid slave among devices: %+v", mixed)
	}
	if redirdevsWithInvalidSourceSlave(`<domain><devices><redirfilter><usbdev allow="yes"></usbdev></redirfilter><serial type="tcp"><source slave=""></source></serial></devices></domain>`) != nil {
		t.Fatal("filter rule or serial was marked as a redirection device")
	}
	if redirdevsWithInvalidSourceSlave(`<domain><devices><redirdev type="tcp" bus="usb"><source master="maybe" tls="yes"></source><slave>no</slave></redirdev></devices></domain>`) != nil {
		t.Fatal("source master or nested slave was treated as the source slave")
	}
	if redirdevsWithInvalidSourceSlave("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithInvalidSourceSlave("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevSourceSlave(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevSourceSlaves": []missingRedirdevSourceSlave{{Label: "tcp · usb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourceslave", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向来源从端", "source", "slave", "非负整数", "不改设备", "data-tip", "没有写明 USB 重定向来源主端", "tcp · usb", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevsourceslave", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源从端已写成非负整数，或已省略") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
