package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestPstoresWithoutBackend(t *testing.T) {
	if pstoresWithoutBackend(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without pstore was marked")
	}
	if pstoresWithoutBackend(`<domain><devices><pstore></pstore></devices></domain>`) {
		t.Fatal("pstore without backend was marked")
	}
	if pstoresWithoutBackend(`<domain><devices><pstore backend="acpi-erst"><size unit="KiB">1024</size></pstore></devices></domain>`) {
		t.Fatal("acpi-erst backend was marked")
	}
	if pstoresWithoutBackend(`<domain><devices><pstore backend="ACPI-ERST"></pstore></devices></domain>`) {
		t.Fatal("case-insensitive acpi-erst backend was marked")
	}
	if pstoresWithoutBackend(`<domain><devices><shmem name="extra"><size unit="KiB">4</size></shmem></devices></domain>`) {
		t.Fatal("shared memory was treated as a pstore")
	}
	if !pstoresWithoutBackend(`<domain><devices><pstore backend=""></pstore></devices></domain>`) {
		t.Fatal("blank backend was not marked")
	}
	if !pstoresWithoutBackend(`<domain><devices><pstore backend="  "></pstore></devices></domain>`) {
		t.Fatal("whitespace backend was not marked")
	}
	for _, value := range []string{"memory", "acpi", "acpi_erst", "erst"} {
		if !pstoresWithoutBackend(`<domain><devices><pstore backend="` + value + `"></pstore></devices></domain>`) {
			t.Fatalf("backend %s was not marked", value)
		}
	}
	if !pstoresWithoutBackend(`<domain><devices><pstore backend="acpi-erst"></pstore><pstore backend="memory"></pstore></devices></domain>`) {
		t.Fatal("one unusable backend among stores was not marked")
	}
	if pstoresWithoutBackend(`<domain><devices><memory model="nvdimm"><source><backend>memory</backend></source></memory></devices></domain>`) {
		t.Fatal("memory device backend was treated as the pstore backend")
	}
	if pstoresWithoutBackend(`<domain><devices><pstore><backend>memory</backend><size unit="KiB">1024</size></pstore></devices></domain>`) {
		t.Fatal("nested backend was treated as the pstore backend attribute")
	}
	if pstoresWithoutBackend(`<domain><devices><tpm model="tpm-tis"><backend type="emulator"></backend></tpm></devices></domain>`) {
		t.Fatal("tpm backend was treated as a pstore")
	}
	if pstoresWithoutBackend(`<domain><pstore backend="memory"></pstore></domain>`) {
		t.Fatal("pstore outside devices was marked")
	}
	if pstoresWithoutBackend("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if pstoresWithoutBackend("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingPstoreBackend(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingPstoreBackend": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpstorebackend", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明持久存储后端", "backend", "acpi-erst", "不改持久存储", "data-tip", "没有写明持久存储大小单位"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"memory", "/var/lib", `backend=""`} {
		if strings.Contains(body, secret) {
			t.Fatalf("notice leaked %s", secret)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpstorebackend", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有 pstore，但没有把 backend") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "持久存储后端已写成 acpi-erst，没有填写 backend，没有持久存储，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
