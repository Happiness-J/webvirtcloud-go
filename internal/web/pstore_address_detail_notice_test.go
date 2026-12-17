package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestPstoresWithMissingAddressDetail(t *testing.T) {
	if pstoresWithMissingAddressDetail(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without pstore was marked")
	}
	if pstoresWithMissingAddressDetail(`<domain><devices><pstore backend="acpi-erst"></pstore></devices></domain>`) {
		t.Fatal("omitted address was marked")
	}
	if pstoresWithMissingAddressDetail(`<domain><devices><pstore backend="acpi-erst"><address></address></pstore></devices></domain>`) {
		t.Fatal("address without a type was marked")
	}
	if pstoresWithMissingAddressDetail(`<domain><devices><pstore backend="acpi-erst"><address type="" bus=""></address></pstore></devices></domain>`) {
		t.Fatal("empty address type was marked")
	}
	if pstoresWithMissingAddressDetail(`<domain><devices><pstore backend="acpi-erst"><address type="other" bus=""></address></pstore></devices></domain>`) {
		t.Fatal("unknown address type was marked")
	}
	if pstoresWithMissingAddressDetail(`<domain><devices><pstore backend="acpi-erst"><address type=" usb " bus=""></address></pstore></devices></domain>`) {
		t.Fatal("spaced address type was marked")
	}
	for _, value := range []string{"pci", "drive", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned"} {
		if pstoresWithMissingAddressDetail(`<domain><devices><pstore backend="acpi-erst"><address type="` + value + `"></address></pstore></devices></domain>`) {
			t.Fatalf("address type %s without a required detail was marked", value)
		}
	}
	if !pstoresWithMissingAddressDetail(`<domain><devices><pstore backend="acpi-erst"><address type="usb" bus="  "></address></pstore></devices></domain>`) {
		t.Fatal("blank usb bus was not marked")
	}
	if pstoresWithMissingAddressDetail(`<domain><devices><pstore backend="acpi-erst"><address type="usb" bus="0"></address></pstore></devices></domain>`) {
		t.Fatal("usb bus was marked")
	}
	if !pstoresWithMissingAddressDetail(`<domain><devices><pstore backend="acpi-erst"><address type="virtio-serial" bus="0" port="1"></address></pstore></devices></domain>`) {
		t.Fatal("virtio-serial without controller was not marked")
	}
	if !pstoresWithMissingAddressDetail(`<domain><devices><pstore backend="acpi-erst"><address type="ccid" controller="  "></address></pstore></devices></domain>`) {
		t.Fatal("blank ccid controller was not marked")
	}
	if pstoresWithMissingAddressDetail(`<domain><devices><pstore backend="acpi-erst"><address type="ccid" controller="0"></address></pstore></devices></domain>`) {
		t.Fatal("ccid controller was marked")
	}
	if pstoresWithMissingAddressDetail(`<domain><devices><pstore backend="acpi-erst"><address type="virtio-serial" controller="1"></address></pstore></devices></domain>`) {
		t.Fatal("virtio-serial controller was marked")
	}
	if !pstoresWithMissingAddressDetail(`<domain><devices><pstore><address type="usb" bus=""></address></pstore></devices></domain>`) {
		t.Fatal("unnamed pstore was not marked")
	}
	if !pstoresWithMissingAddressDetail(`<domain><devices><pstore backend="acpi-erst"><address type="usb" bus="1"></address></pstore><pstore backend="memory"></pstore><pstore backend="acpi-erst"><address type="ccid"></address></pstore></devices></domain>`) {
		t.Fatal("mixed stores were not marked")
	}
	if pstoresWithMissingAddressDetail(`<domain><devices><pstore backend="acpi-erst" bus=""><address type="pci"></address></pstore></devices></domain>`) {
		t.Fatal("pstore bus was treated as an address detail")
	}
	if pstoresWithMissingAddressDetail(`<domain><devices><sound model="ich9"><address type="usb"></address></sound></devices></domain>`) {
		t.Fatal("sound address detail was marked as persistent storage")
	}
	if pstoresWithMissingAddressDetail(`<domain><devices><pstore backend="acpi-erst"><path><address type="usb"></address></path></pstore></devices></domain>`) {
		t.Fatal("nested address was marked")
	}
	if pstoresWithMissingAddressDetail(`<domain><devices><interface type="bridge"><address type="usb"></address></interface><pstore backend="acpi-erst"><address type="pci"></address></pstore></devices></domain>`) {
		t.Fatal("interface address detail was treated as the persistent-storage address detail")
	}
	if pstoresWithMissingAddressDetail(`<domain><pstore backend="acpi-erst"><address type="usb"></address></pstore></domain>`) {
		t.Fatal("pstore outside devices was marked")
	}
	if pstoresWithMissingAddressDetail("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if pstoresWithMissingAddressDetail("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingPstoreAddressDetail(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingPstoreAddressDetail": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpstoreaddressdetail", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明持久存储地址细节", "usb", "virtio-serial", "ccid", "controller", "不改持久存储", "不显示地址细节", "data-tip", "没有写明持久存储地址"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"bus=\"\"", "controller=\"\"", "0x1a"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an address detail via %s: %s", secret, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpstoreaddressdetail", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些持久存储已有已知 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "持久存储地址细节已写明或已省略，没有持久存储，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
