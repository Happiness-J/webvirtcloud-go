package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestHostdevsWithoutManaged(t *testing.T) {
	if hostdevsWithoutManaged(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a host device was marked")
	}
	if !hostdevsWithoutManaged(`<domain><devices><hostdev mode="subsystem" type="pci"><driver name="vfio"></driver></hostdev></devices></domain>`) {
		t.Fatal("host device without managed was not marked")
	}
	if !hostdevsWithoutManaged(`<domain><devices><hostdev type="usb" managed="  "></hostdev></devices></domain>`) {
		t.Fatal("blank managed was not marked")
	}
	if !hostdevsWithoutManaged(`<domain><devices><hostdev type="pci" managed="other"></hostdev></devices></domain>`) {
		t.Fatal("unknown managed value was not marked")
	}
	for _, value := range []string{"yes", "no", "YES"} {
		if hostdevsWithoutManaged(`<domain><devices><hostdev type="pci" managed="` + value + `"></hostdev></devices></domain>`) {
			t.Fatalf("%s was marked", value)
		}
	}
	if !hostdevsWithoutManaged(`<domain><devices><hostdev type="pci" managed="yes"></hostdev><hostdev type="usb"></hostdev></devices></domain>`) {
		t.Fatal("one unset managed value among known values was not marked")
	}
	if hostdevsWithoutManaged(`<domain><devices><hostdev managed="no"></hostdev></devices></domain>`) {
		t.Fatal("known managed value without a type was marked")
	}
	if hostdevsWithoutManaged(`<domain><devices><iommu model="intel"></iommu></devices></domain>`) {
		t.Fatal("IOMMU without a host device was marked")
	}
	if hostdevsWithoutManaged("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if hostdevsWithoutManaged("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingHostdevManaged(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingHostdevManaged": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevmanaged", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明直通设备托管", "managed", "yes", "no", "不改设备", "data-tip", "没有写明直通设备类型", "没有写明直通设备驱动"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinghostdevmanaged", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有直通设备，但没有把 managed") {
		t.Fatal("empty data rendered the missing notice")
	}
}
