package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithoutDriver(t *testing.T) {
	if hostdevsWithoutDriver(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a host device was marked")
	}
	if !hostdevsWithoutDriver(`<domain><devices><hostdev mode="subsystem" type="pci"></hostdev></devices></domain>`) {
		t.Fatal("host device without a driver was not marked")
	}
	if !hostdevsWithoutDriver(`<domain><devices><hostdev type="pci"><driver name="  "></driver></hostdev></devices></domain>`) {
		t.Fatal("blank driver was not marked")
	}
	if !hostdevsWithoutDriver(`<domain><devices><hostdev type="usb"><driver name="other"></driver></hostdev></devices></domain>`) {
		t.Fatal("unknown driver was not marked")
	}
	for _, name := range []string{"kvm", "vfio"} {
		if hostdevsWithoutDriver(`<domain><devices><hostdev type="pci"><driver name="` + name + `"></driver></hostdev></devices></domain>`) {
			t.Fatalf("%s was marked", name)
		}
	}
	if !hostdevsWithoutDriver(`<domain><devices><hostdev type="pci"><driver name="vfio"></driver></hostdev><hostdev type="usb"></hostdev></devices></domain>`) {
		t.Fatal("one unset driver among known drivers was not marked")
	}
	if hostdevsWithoutDriver(`<domain><devices><hostdev><driver name="vfio"></driver></hostdev></devices></domain>`) {
		t.Fatal("known driver without a type was marked")
	}
	if hostdevsWithoutDriver(`<domain><devices><iommu model="intel"></iommu></devices></domain>`) {
		t.Fatal("IOMMU without a host device was marked")
	}
	if hostdevsWithoutDriver("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if hostdevsWithoutDriver("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHostdevDriver(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevDriver": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevdriver", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备驱动", "driver", "vfio", "kvm", "不改设备", "data-tip", "没有写明直通设备类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevdriver", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有直通设备，但没有把 driver") {
		t.Fatal("empty data rendered the missing notice")
	}
}
