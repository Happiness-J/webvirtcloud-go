package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRedirdevsWithoutType(t *testing.T) {
	if redirdevsWithoutType(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a redirection device was marked")
	}
	if !redirdevsWithoutType(`<domain><devices><redirdev bus="usb"></redirdev></devices></domain>`) {
		t.Fatal("redirdev without a type was not marked")
	}
	if !redirdevsWithoutType(`<domain><devices><redirdev bus="usb" type="other"></redirdev></devices></domain>`) {
		t.Fatal("unknown type was not marked")
	}
	for _, kind := range []string{"spicevmc", "tcp", "unix"} {
		if redirdevsWithoutType(`<domain><devices><redirdev bus="usb" type="` + kind + `"></redirdev></devices></domain>`) {
			t.Fatalf("%s was marked", kind)
		}
	}
	if !redirdevsWithoutType(`<domain><devices><redirdev bus="usb" type="spicevmc"></redirdev><redirdev bus="usb"></redirdev></devices></domain>`) {
		t.Fatal("one redirdev without a type was not marked")
	}
	if redirdevsWithoutType(`<domain><devices><controller type="usb" model="ich9-ehci1"></controller></devices></domain>`) {
		t.Fatal("USB controller without a redirdev was marked")
	}
	if redirdevsWithoutType("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if redirdevsWithoutType("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingRedirdevType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRedirdevType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevtype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 USB 重定向类型", "redirdev", "type", "不改设备", "data-tip", "USB 控制器仍是老式分控"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingredirdevtype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有 USB 重定向设备") {
		t.Fatal("empty data rendered the missing notice")
	}
}
