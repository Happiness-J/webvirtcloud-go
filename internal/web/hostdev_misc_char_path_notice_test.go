package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidMiscCharPath(t *testing.T) {
	blank := hostdevsWithInvalidMiscCharPath(`<domain><devices><hostdev type="misc"><source><char></char></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "misc" {
		t.Fatalf("blank char = %+v", blank)
	}
	spaces := hostdevsWithInvalidMiscCharPath(`<domain><devices><hostdev type=" MISC "><source><char>   </char></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "MISC" {
		t.Fatalf("spaces = %+v", spaces)
	}
	relative := hostdevsWithInvalidMiscCharPath(`<domain><devices><hostdev type="misc"><source><char>dev/disk</char></source></hostdev></devices></domain>`)
	if len(relative) != 1 || relative[0].Type != "misc" {
		t.Fatalf("relative = %+v", relative)
	}
	padded := hostdevsWithInvalidMiscCharPath(`<domain><devices><hostdev type="misc"><source><char> /dev/disk </char></source></hostdev></devices></domain>`)
	if len(padded) != 1 || padded[0].Type != "misc" {
		t.Fatalf("padded = %+v", padded)
	}
	broken := hostdevsWithInvalidMiscCharPath(`<domain><devices><hostdev type="misc"><source><char>/dev/disk
</char></source></hostdev></devices></domain>`)
	if len(broken) != 1 || broken[0].Type != "misc" {
		t.Fatalf("broken = %+v", broken)
	}
	nested := hostdevsWithInvalidMiscCharPath(`<domain><devices><hostdev type="misc"><source><char><path>/dev/disk</path></char></source></hostdev></devices></domain>`)
	if len(nested) != 1 || nested[0].Type != "misc" {
		t.Fatalf("nested = %+v", nested)
	}
	mixed := hostdevsWithInvalidMiscCharPath(`<domain><devices><hostdev type="misc"><source><char>/dev/disk</char></source></hostdev><hostdev type="misc"><source><char></char></source></hostdev><hostdev type="misc"><source protocol="vhost"/></hostdev><hostdev type="misc"><source><char>/dev/disk2</char></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "misc" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidMiscCharPath(`<domain><devices><hostdev type="storage"><source><char></char></source></hostdev></devices></domain>`) != nil {
		t.Fatal("storage device was marked")
	}
	if hostdevsWithInvalidMiscCharPath(`<domain><devices><hostdev type="net"><source><char>dev/disk</char></source></hostdev></devices></domain>`) != nil {
		t.Fatal("net device was marked")
	}
	if hostdevsWithInvalidMiscCharPath(`<domain><devices><hostdev type="misc"><char>/dev/disk</char></hostdev></devices></domain>`) != nil {
		t.Fatal("char outside source was marked")
	}
	if hostdevsWithInvalidMiscCharPath(`<domain><devices><hostdev type="misc"><source protocol="vhost"><char>/dev/disk</char></source></hostdev></devices></domain>`) != nil {
		t.Fatal("usable source char was marked because of protocol")
	}
	if hostdevsWithInvalidMiscCharPath(`<domain><devices><disk type="file"><source><char></char></source></disk></devices></domain>`) != nil {
		t.Fatal("disk char was treated as a host device")
	}
	if hostdevsWithInvalidMiscCharPath(`<domain><devices><serial type="dev"><source><char></char></source></serial></devices></domain>`) != nil {
		t.Fatal("serial char was treated as a host device")
	}
	if hostdevsWithInvalidMiscCharPath("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithInvalidMiscCharPath("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevMiscCharPath(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevMiscCharPath": []missingHostdevMiscCharPath{{Type: "misc"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevmisccharpath", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备字符路径", "misc", "source", "char", "绝对路径", "不改设备", "data-tip", "没有写明直通设备类型", "不显示路径"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, hidden := range []string{"/dev/", "disk"} {
		if strings.Contains(body, hidden) {
			t.Fatalf("rendered path fragment %s", hidden)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevmisccharpath", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 source 的 char") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备字符路径已是绝对路径，没有填写 char，不是 misc 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
