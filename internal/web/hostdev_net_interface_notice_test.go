package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithBlankNetInterface(t *testing.T) {
	blank := hostdevsWithBlankNetInterface(`<domain><devices><hostdev type="net"><source><interface></interface></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "net" {
		t.Fatalf("blank interface = %+v", blank)
	}
	spaces := hostdevsWithBlankNetInterface(`<domain><devices><hostdev type=" NET "><source><interface>   </interface></source></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "NET" {
		t.Fatalf("spaces = %+v", spaces)
	}
	nested := hostdevsWithBlankNetInterface(`<domain><devices><hostdev type="net"><source><interface><name></name></interface></source></hostdev></devices></domain>`)
	if len(nested) != 1 || nested[0].Type != "net" {
		t.Fatalf("nested = %+v", nested)
	}
	broken := hostdevsWithBlankNetInterface(`<domain><devices><hostdev type="net"><source><interface>
</interface></source></hostdev></devices></domain>`)
	if len(broken) != 1 || broken[0].Type != "net" {
		t.Fatalf("broken = %+v", broken)
	}
	if hostdevsWithBlankNetInterface(`<domain><devices><hostdev type="net"><source><interface><name>eth0</name></interface></source></hostdev></devices></domain>`) != nil {
		t.Fatal("nested name was marked as empty")
	}
	mixed := hostdevsWithBlankNetInterface(`<domain><devices><hostdev type="net"><source><interface>eth0</interface></source></hostdev><hostdev type="net"><source><interface></interface></source></hostdev><hostdev type="net"><source protocol="vhost"/></hostdev><hostdev type="net"><source><interface>eth1</interface></source></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "net" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithBlankNetInterface(`<domain><devices><hostdev type="misc"><source><interface></interface></source></hostdev></devices></domain>`) != nil {
		t.Fatal("misc device was marked")
	}
	if hostdevsWithBlankNetInterface(`<domain><devices><hostdev type="storage"><source><interface> </interface></source></hostdev></devices></domain>`) != nil {
		t.Fatal("storage device was marked")
	}
	if hostdevsWithBlankNetInterface(`<domain><devices><hostdev type="net"><interface></interface></hostdev></devices></domain>`) != nil {
		t.Fatal("interface outside source was marked")
	}
	if hostdevsWithBlankNetInterface(`<domain><devices><hostdev type="net"><source protocol="vhost"><interface>eth0</interface></source></hostdev></devices></domain>`) != nil {
		t.Fatal("filled interface was marked because of protocol")
	}
	if hostdevsWithBlankNetInterface(`<domain><devices><interface type="network"><source><interface></interface></source></interface></devices></domain>`) != nil {
		t.Fatal("guest interface was treated as a host device")
	}
	if hostdevsWithBlankNetInterface("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if hostdevsWithBlankNetInterface("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingHostdevNetInterface(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevNetInterface": []missingHostdevNetInterface{{Type: "net"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevnetinterface", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备网卡接口", "net", "source", "interface", "为空", "不改设备", "data-tip", "没有写明直通设备类型", "不显示接口名"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, hidden := range []string{"eth0", "enp"} {
		if strings.Contains(body, hidden) {
			t.Fatalf("rendered interface name fragment %s", hidden)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevnetinterface", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备已填写 source 的 interface") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "直通设备网卡接口已填写，没有填写 interface，不是 net 直通，没有直通设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
