package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestPstoresWithoutPath(t *testing.T) {
	if pstoresWithoutPath(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without pstore was marked")
	}
	for _, value := range []string{"/var/lib/libvirt/pstore/guest", "/dev/pmem0"} {
		if pstoresWithoutPath(`<domain><devices><pstore path="` + value + `" backend="acpi-erst"><size unit="KiB">1024</size></pstore></devices></domain>`) {
			t.Fatalf("absolute path %q was marked", value)
		}
	}
	if !pstoresWithoutPath(`<domain><devices><pstore backend="acpi-erst"></pstore></devices></domain>`) {
		t.Fatal("missing path was not marked")
	}
	if !pstoresWithoutPath(`<domain><devices><pstore path=""></pstore></devices></domain>`) {
		t.Fatal("blank path was not marked")
	}
	if !pstoresWithoutPath(`<domain><devices><pstore path="  "></pstore></devices></domain>`) {
		t.Fatal("whitespace path was not marked")
	}
	if !pstoresWithoutPath(`<domain><devices><pstore path="guest.pstore"></pstore></devices></domain>`) {
		t.Fatal("relative path was not marked")
	}
	if !pstoresWithoutPath(`<domain><devices><pstore path=" /var/lib/libvirt/pstore/guest "></pstore></devices></domain>`) {
		t.Fatal("padded absolute path was not marked")
	}
	if !pstoresWithoutPath(`<domain><devices><pstore path="/var/lib/libvirt/pstore/guest"></pstore><pstore path="guest.pstore"></pstore></devices></domain>`) {
		t.Fatal("one unusable path among stores was not marked")
	}
	if pstoresWithoutPath(`<domain><devices><shmem name="extra"><size unit="KiB">4</size></shmem></devices></domain>`) {
		t.Fatal("shared memory was treated as a pstore")
	}
	if pstoresWithoutPath(`<domain><devices><memory model="nvdimm"><source><path></path></source></memory></devices></domain>`) {
		t.Fatal("memory device path was treated as the pstore path")
	}
	if !pstoresWithoutPath(`<domain><devices><pstore backend="acpi-erst"><path>/var/lib/libvirt/pstore/guest</path><size unit="KiB">1024</size></pstore></devices></domain>`) {
		t.Fatal("nested path was treated as the pstore path attribute")
	}
	if pstoresWithoutPath(`<domain><devices><disk device="disk"><source file="/var/lib/libvirt/images/guest.qcow2"/></disk></devices></domain>`) {
		t.Fatal("disk source was treated as a pstore")
	}
	if pstoresWithoutPath(`<domain><pstore path="guest.pstore"></pstore></domain>`) {
		t.Fatal("pstore outside devices was marked")
	}
	if pstoresWithoutPath("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if pstoresWithoutPath("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingPstorePath(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingPstorePath": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpstorepath", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明持久存储路径", "path", "绝对路径", "不显示路径", "不改持久存储", "data-tip", "没有写明持久存储后端"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"/var/lib", "guest.pstore", `path=""`} {
		if strings.Contains(body, secret) {
			t.Fatalf("notice leaked %s", secret)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpstorepath", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有 pstore，但没有把 path") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "持久存储路径已是绝对路径，没有持久存储，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
