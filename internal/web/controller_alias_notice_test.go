package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestControllersWithoutAlias(t *testing.T) {
	if controllersWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a controller was marked")
	}
	missing := controllersWithoutAlias(`<domain><devices><controller type="scsi" index="0" model="virtio-scsi"><driver name="qemu"></driver></controller></devices></domain>`)
	if len(missing) != 1 || missing[0].Type != "scsi" || missing[0].Index != "0" {
		t.Fatal("controller without an alias was not marked")
	}
	blank := controllersWithoutAlias(`<domain><devices><controller type="usb" index="1"><alias name="  "></alias></controller></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "usb" || blank[0].Index != "1" {
		t.Fatal("blank alias was not marked")
	}
	unnamed := controllersWithoutAlias(`<domain><devices><controller></controller></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Type != "" || unnamed[0].Index != "" {
		t.Fatal("controller without type or index was not marked")
	}
	if controllersWithoutAlias(`<domain><devices><controller type="pci" index="0" model="pcie-root"><alias name="ua-pci"></alias></controller></devices></domain>`) != nil {
		t.Fatal("named alias was marked")
	}
	mixed := controllersWithoutAlias(`<domain><devices><controller type="pci" index="0"><alias name="ua-pci"></alias></controller><controller type="scsi" index="1" model="virtio-scsi"></controller></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "scsi" || mixed[0].Index != "1" {
		t.Fatal("one missing alias among named aliases was not marked")
	}
	if controllersWithoutAlias("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if controllersWithoutAlias("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingControllerAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingControllerAliases": []missingControllerAlias{{Type: "scsi", Index: "0"}, {Index: "1"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrolleralias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明控制器别名", "alias", "不改控制器", "data-tip", "没有写明控制器驱动", "scsi", "0", "未写类型", "1"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingcontrolleralias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些控制器没有填写 alias name") {
		t.Fatal("empty data rendered the missing notice")
	}
}
