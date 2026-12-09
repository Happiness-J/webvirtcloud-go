package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithoutAlias(t *testing.T) {
	if hostdevsWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a host device was marked")
	}
	missing := hostdevsWithoutAlias(`<domain><devices><hostdev mode="subsystem" type="pci"><driver name="vfio"></driver><source><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"></address></source></hostdev></devices></domain>`)
	if len(missing) != 1 || missing[0].Type != "pci" {
		t.Fatal("host device without an alias was not marked")
	}
	blank := hostdevsWithoutAlias(`<domain><devices><hostdev type="usb"><alias name="  "></alias></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" {
		t.Fatal("blank alias was not marked")
	}
	unnamed := hostdevsWithoutAlias(`<domain><devices><hostdev></hostdev></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" {
		t.Fatal("host device without a type was not marked")
	}
	if hostdevsWithoutAlias(`<domain><devices><hostdev type="pci"><alias name="ua-gpu"></alias><driver name="vfio"></driver></hostdev></devices></domain>`) != nil {
		t.Fatal("named alias was marked")
	}
	mixed := hostdevsWithoutAlias(`<domain><devices><hostdev type="pci"><alias name="ua-gpu"></alias></hostdev><hostdev type="mdev"></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "mdev" {
		t.Fatal("one missing alias among named aliases was not marked")
	}
	if hostdevsWithoutAlias("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if hostdevsWithoutAlias("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHostdevAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevAliases": []missingHostdevAlias{{Type: "pci"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevalias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备别名", "alias", "不改设备", "data-tip", "没有写明直通设备类型", "pci", "未写类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevalias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通设备没有填写 alias name") {
		t.Fatal("empty data rendered the missing notice")
	}
}
