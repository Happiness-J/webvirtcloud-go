package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithInvalidMdevModel(t *testing.T) {
	if hostdevsWithInvalidMdevModel(`<domain><devices><hostdev mode="subsystem" type="mdev" model="vfio-pci" managed="yes"><source><address uuid="12345678-1234-1234-1234-123456789abc"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("vfio-pci model marked")
	}
	for _, value := range []string{"vfio-ccw", "vfio-ap", " VFIO-PCI "} {
		if hostdevsWithInvalidMdevModel(`<domain><devices><hostdev type="mdev" model="`+value+`"></hostdev></devices></domain>`) != nil {
			t.Fatalf("model %q marked", value)
		}
	}
	blank := hostdevsWithInvalidMdevModel(`<domain><devices><hostdev type="mdev" model=""><source><address uuid="12345678-1234-1234-1234-123456789abc"/></source></hostdev></devices></domain>`)
	if len(blank) != 1 || blank[0].Type != "mdev" {
		t.Fatalf("blank model = %+v", blank)
	}
	spaces := hostdevsWithInvalidMdevModel(`<domain><devices><hostdev type=" MDEV " model="   "></hostdev></devices></domain>`)
	if len(spaces) != 1 || spaces[0].Type != "MDEV" {
		t.Fatalf("spaced model = %+v", spaces)
	}
	other := hostdevsWithInvalidMdevModel(`<domain><devices><hostdev type="mdev" model="vfio-pci-noiommu"></hostdev></devices></domain>`)
	if len(other) != 1 || other[0].Type != "mdev" {
		t.Fatalf("other model = %+v", other)
	}
	mixed := hostdevsWithInvalidMdevModel(`<domain><devices><hostdev type="mdev" model="vfio-pci"></hostdev><hostdev type="mdev" model=""></hostdev><hostdev type="mdev"><source><address uuid="12345678-1234-1234-1234-123456789abc"/></source></hostdev><hostdev type="mdev" model="vfio-ap"></hostdev></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Type != "mdev" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if hostdevsWithInvalidMdevModel(`<domain><devices><hostdev type="pci" model="vfio-pci"><source><address domain="0x0000" bus="0x00" slot="0x02" function="0x0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("pci model marked")
	}
	if hostdevsWithInvalidMdevModel(`<domain><devices><hostdev type="scsi" model="maybe"><source><adapter name="scsi_host0"/></source></hostdev></devices></domain>`) != nil {
		t.Fatal("scsi model marked")
	}
	if hostdevsWithInvalidMdevModel(`<domain><devices><interface type="hostdev" model="virtio"><source/></interface></devices></domain>`) != nil {
		t.Fatal("interface model marked")
	}
	if hostdevsWithInvalidMdevModel("<not") != nil {
		t.Fatal("invalid xml marked")
	}
	if hostdevsWithInvalidMdevModel("  ") != nil {
		t.Fatal("blank xml marked")
	}
}

func TestVMDetailRendersMissingHostdevMdevModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevMdevModel": []missingHostdevMdevModel{{Type: "mdev"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevmdevmodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{
		"没有写明直通设备中介型号",
		"没有 model 属性不标",
		"不是 mdev 不标",
		"vfio-pci",
		"vfio-ccw",
		"vfio-ap",
		"没有写明直通设备类型",
		"不改设备",
		"<code>mdev</code>",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %q in %s", want, body)
		}
	}
	if strings.Contains(body, "uuid") || strings.Contains(body, "12345678") {
		t.Fatalf("model notice shows an identifier: %s", body)
	}

	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevmdevmodel", empty); err != nil {
		t.Fatal(err)
	}
	quiet := rendered.String()
	if strings.Contains(quiet, "<li>") || strings.Contains(quiet, "<code>") {
		t.Fatalf("empty page listed a device: %s", quiet)
	}
	if !strings.Contains(quiet, "没有填写 model") || !strings.Contains(quiet, "不是 mdev") {
		t.Fatalf("empty page = %s", quiet)
	}
}
