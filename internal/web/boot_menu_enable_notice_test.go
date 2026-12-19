package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidBootMenuEnable(t *testing.T) {
	if invalidBootMenuEnable(`<domain><os><bootmenu enable="yes" timeout="3000"/></os></domain>`) {
		t.Fatal("yes is a usable boot menu switch")
	}
	if invalidBootMenuEnable(`<domain><os><bootmenu enable=" NO "/></os></domain>`) {
		t.Fatal("trimmed no is a usable boot menu switch")
	}
	if invalidBootMenuEnable(`<domain><os><bootmenu enable="Yes" timeout="0"/></os></domain>`) {
		t.Fatal("yes is a usable boot menu switch regardless of case")
	}
	if !invalidBootMenuEnable(`<domain><os><bootmenu enable=""/></os></domain>`) {
		t.Fatal("empty enable is not usable")
	}
	if !invalidBootMenuEnable(`<domain><os><bootmenu enable="maybe" timeout="10"/></os></domain>`) {
		t.Fatal("a value other than yes or no is not usable")
	}
	if !invalidBootMenuEnable(`<domain><os><bootmenu enable=" yes no "/></os></domain>`) {
		t.Fatal("combined values are not a usable switch")
	}
	if invalidBootMenuEnable(`<domain><os><bootmenu timeout="3000"/></os></domain>`) {
		t.Fatal("omitted enable is not marked")
	}
	if invalidBootMenuEnable(`<domain><os><nvram format="qed">/var/lib/libvirt/qemu/nvram/demo_VARS.fd</nvram></os></domain>`) {
		t.Fatal("nvram format is not a boot menu switch")
	}
	if invalidBootMenuEnable(`<domain><os><loader readonly="yes" secure="yes" type="pflash">/usr/share/OVMF/OVMF_CODE.fd</loader></os></domain>`) {
		t.Fatal("loader is not a boot menu switch")
	}
	if invalidBootMenuEnable(`<domain><devices><disk device="disk"><bootmenu enable=""/></disk></devices></domain>`) {
		t.Fatal("bootmenu outside os is not marked")
	}
	if invalidBootMenuEnable(`<domain><sysinfo><bootmenu enable=""/></sysinfo></domain>`) {
		t.Fatal("bootmenu outside os is not marked")
	}
	if invalidBootMenuEnable(`<domain><os><type>hvm</type></os></domain>`) {
		t.Fatal("domain without bootmenu is not marked")
	}
	if invalidBootMenuEnable(`<domain><os><bootmenu enable="yes"></os>`) {
		t.Fatal("unreadable definition is not marked")
	}
	if invalidBootMenuEnable("  ") {
		t.Fatal("blank definition is not marked")
	}
}

func TestVMDetailRendersInvalidBootMenuEnable(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidBootMenuEnable": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidbootmenuenable", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明启动菜单开关", "bootmenu", "enable", "不显示开关", "不改启动菜单", "data-tip", "没有写明固件变量格式"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, ">maybe<") || strings.Contains(body, "format=") || strings.Contains(body, "timeout=") {
		t.Fatal("notice showed a switch, timeout, or format as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidbootmenuenable", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "定义读不到") {
		t.Fatal(rendered.String())
	}
}
