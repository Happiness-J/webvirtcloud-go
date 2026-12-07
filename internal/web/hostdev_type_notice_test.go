package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithoutType(t *testing.T) {
	if hostdevsWithoutType(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a host device was marked")
	}
	if !hostdevsWithoutType(`<domain><devices><hostdev mode="subsystem"></hostdev></devices></domain>`) {
		t.Fatal("host device without a type was not marked")
	}
	if !hostdevsWithoutType(`<domain><devices><hostdev type="other"></hostdev></devices></domain>`) {
		t.Fatal("unknown type was not marked")
	}
	for _, kind := range []string{"pci", "usb", "scsi", "scsi_host", "mdev", "net"} {
		if hostdevsWithoutType(`<domain><devices><hostdev mode="subsystem" type="` + kind + `"></hostdev></devices></domain>`) {
			t.Fatalf("%s was marked", kind)
		}
	}
	if !hostdevsWithoutType(`<domain><devices><iommu model="intel"></iommu><hostdev></hostdev></devices></domain>`) {
		t.Fatal("IOMMU beside an untyped host device was not marked")
	}
	if hostdevsWithoutType(`<domain><devices><iommu model="intel"></iommu></devices></domain>`) {
		t.Fatal("IOMMU without a host device was marked")
	}
	if hostdevsWithoutType("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if hostdevsWithoutType("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHostdevType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevtype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备类型", "hostdev", "type", "不改设备", "data-tip", "没有 IOMMU"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevtype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有直通设备") {
		t.Fatal("empty data rendered the missing notice")
	}
}
