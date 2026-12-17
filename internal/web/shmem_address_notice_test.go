package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestShmemsWithoutAddress(t *testing.T) {
	if shmemsWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without shared memory was marked")
	}
	missing := shmemsWithoutAddress(`<domain><devices><shmem name="extra"><size unit="MiB">4</size></shmem></devices></domain>`)
	if len(missing) != 1 || missing[0].Name != "extra" {
		t.Fatal("shared memory without an address type was not marked")
	}
	blank := shmemsWithoutAddress(`<domain><devices><shmem name="doorbell"><address type="  "></address></shmem></devices></domain>`)
	if len(blank) != 1 || blank[0].Name != "doorbell" {
		t.Fatal("blank address type was not marked")
	}
	padded := shmemsWithoutAddress(`<domain><devices><shmem name=" extra "></shmem></devices></domain>`)
	if len(padded) != 1 || padded[0].Name != "extra" {
		t.Fatal("name was not trimmed")
	}
	unnamed := shmemsWithoutAddress(`<domain><devices><shmem></shmem></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Name != "" {
		t.Fatal("shared memory without a name or address was not marked")
	}
	if shmemsWithoutAddress(`<domain><devices><shmem name="extra"><address type="pci"></address></shmem></devices></domain>`) != nil {
		t.Fatal("shared memory with an address type was marked")
	}
	if shmemsWithoutAddress(`<domain><devices><shmem name="extra"><address type="custom"></address></shmem></devices></domain>`) != nil {
		t.Fatal("filled unknown address type was marked")
	}
	mixed := shmemsWithoutAddress(`<domain><devices><shmem name="ok"><address type="isa"></address></shmem><shmem name="bad"></shmem></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Name != "bad" {
		t.Fatal("one unset address among addressed devices was not marked")
	}
	server := shmemsWithoutAddress(`<domain><devices><shmem name="extra"><server path="/tmp/ivshmem.sock"></server></shmem></devices></domain>`)
	if len(server) != 1 || server[0].Name != "extra" {
		t.Fatal("server path was treated as an address")
	}
	nested := shmemsWithoutAddress(`<domain><devices><shmem name="extra"><server><address type="pci"></address></server></shmem></devices></domain>`)
	if len(nested) != 1 || nested[0].Name != "extra" {
		t.Fatal("nested address was treated as the shared-memory address")
	}
	if shmemsWithoutAddress(`<domain><devices><memballoon model="virtio"></memballoon></devices></domain>`) != nil {
		t.Fatal("balloon without an address was marked as shared memory")
	}
	if shmemsWithoutAddress(`<domain><shmem name="extra"></shmem></domain>`) != nil {
		t.Fatal("shared memory outside devices was marked")
	}
	if shmemsWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if shmemsWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingShmemAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingShmemAddresses": []missingShmemAddress{{Name: "doorbell"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明共享内存地址", "address type", "不改共享内存", "data-tip", "没有写明共享内存名称", "doorbell", "未写名称"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些共享内存没有填写 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
