package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestPstoresWithoutAddress(t *testing.T) {
	if pstoresWithoutAddress(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without pstore was marked")
	}
	if !pstoresWithoutAddress(`<domain><devices><pstore backend="acpi-erst"><path>/var/lib/libvirt/pstore</path></pstore></devices></domain>`) {
		t.Fatal("pstore without an address type was not marked")
	}
	if !pstoresWithoutAddress(`<domain><devices><pstore backend="acpi-erst"><address type="  "></address></pstore></devices></domain>`) {
		t.Fatal("blank address type was not marked")
	}
	if !pstoresWithoutAddress(`<domain><devices><pstore></pstore></devices></domain>`) {
		t.Fatal("pstore without a backend or address was not marked")
	}
	if pstoresWithoutAddress(`<domain><devices><pstore backend="acpi-erst"><address type="pci"></address></pstore></devices></domain>`) {
		t.Fatal("pstore with an address type was marked")
	}
	if pstoresWithoutAddress(`<domain><devices><pstore backend="acpi-erst"><address type="custom"></address></pstore></devices></domain>`) {
		t.Fatal("filled unknown address type was marked")
	}
	if !pstoresWithoutAddress(`<domain><devices><pstore backend="acpi-erst"><address type="isa"></address></pstore><pstore backend="memory"></pstore></devices></domain>`) {
		t.Fatal("one unset address among addressed stores was not marked")
	}
	if !pstoresWithoutAddress(`<domain><devices><pstore backend="acpi-erst"><path><address type="pci"></address></path></pstore></devices></domain>`) {
		t.Fatal("nested address was treated as the pstore address")
	}
	if pstoresWithoutAddress(`<domain><devices><shmem name="extra"></shmem></devices></domain>`) {
		t.Fatal("shared memory was marked as a pstore")
	}
	if pstoresWithoutAddress(`<domain><pstore backend="acpi-erst"></pstore></domain>`) {
		t.Fatal("pstore outside devices was marked")
	}
	if pstoresWithoutAddress("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if pstoresWithoutAddress("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingPstoreAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingPstoreAddress": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpstoreaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明持久存储地址", "address type", "不改持久存储", "data-tip", "没有写明持久存储后端"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpstoreaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有 pstore，但没有填写 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "持久存储地址已填写") {
		t.Fatal("quiet state missing")
	}
}
