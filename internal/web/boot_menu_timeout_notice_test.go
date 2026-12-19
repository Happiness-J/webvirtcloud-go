package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidBootMenuTimeout(t *testing.T) {
	if invalidBootMenuTimeout(`<domain><os><bootmenu enable="yes" timeout="3000"/></os></domain>`) {
		t.Fatal("3000 is a usable boot menu timeout")
	}
	if invalidBootMenuTimeout(`<domain><os><bootmenu timeout=" 0 "/></os></domain>`) {
		t.Fatal("trimmed zero is a usable boot menu timeout")
	}
	if invalidBootMenuTimeout(`<domain><os><bootmenu enable="no" timeout="65535"/></os></domain>`) {
		t.Fatal("65535 is a usable boot menu timeout")
	}
	if !invalidBootMenuTimeout(`<domain><os><bootmenu timeout=""/></os></domain>`) {
		t.Fatal("empty timeout is not usable")
	}
	if !invalidBootMenuTimeout(`<domain><os><bootmenu enable="yes" timeout="maybe"/></os></domain>`) {
		t.Fatal("a non-integer timeout is not usable")
	}
	if !invalidBootMenuTimeout(`<domain><os><bootmenu timeout="-1"/></os></domain>`) {
		t.Fatal("a negative timeout is not usable")
	}
	if !invalidBootMenuTimeout(`<domain><os><bootmenu timeout="65536"/></os></domain>`) {
		t.Fatal("a timeout above 65535 is not usable")
	}
	if !invalidBootMenuTimeout(`<domain><os><bootmenu timeout=" 3000 ms "/></os></domain>`) {
		t.Fatal("a timeout with a unit is not usable")
	}
	if !invalidBootMenuTimeout(`<domain><os><bootmenu timeout="+10"/></os></domain>`) {
		t.Fatal("a signed timeout is not usable")
	}
	if invalidBootMenuTimeout(`<domain><os><bootmenu enable="yes"/></os></domain>`) {
		t.Fatal("omitted timeout is not marked")
	}
	if invalidBootMenuTimeout(`<domain><os><bootmenu enable="maybe" timeout="3000"/></os></domain>`) {
		t.Fatal("an unusable switch does not mark a usable timeout")
	}
	if invalidBootMenuTimeout(`<domain><devices><disk device="disk"><bootmenu timeout=""/></disk></devices></domain>`) {
		t.Fatal("bootmenu outside os is not marked")
	}
	if invalidBootMenuTimeout(`<domain><sysinfo><bootmenu timeout=""/></sysinfo></domain>`) {
		t.Fatal("bootmenu outside os is not marked")
	}
	if invalidBootMenuTimeout(`<domain><os><type>hvm</type></os></domain>`) {
		t.Fatal("domain without bootmenu is not marked")
	}
	if invalidBootMenuTimeout(`<domain><os><bootmenu timeout="0"></os>`) {
		t.Fatal("unreadable definition is not marked")
	}
	if invalidBootMenuTimeout("  ") {
		t.Fatal("blank definition is not marked")
	}
}

func TestVMDetailRendersInvalidBootMenuTimeout(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidBootMenuTimeout": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidbootmenutimeout", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动菜单超时", "bootmenu", "timeout", "0 到 65535", "不显示超时", "不改启动菜单", "data-tip", "没有写明启动菜单开关"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, ">maybe<") || strings.Contains(body, "enable=") || strings.Contains(body, "timeout=") {
		t.Fatal("notice showed a timeout, switch, or attribute as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidbootmenutimeout", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "定义读不到") {
		t.Fatal(rendered.String())
	}
}
