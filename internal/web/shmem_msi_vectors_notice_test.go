package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestShmemsWithoutMSIVectors(t *testing.T) {
	if shmemsWithoutMSIVectors(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without shared memory was marked")
	}
	if shmemsWithoutMSIVectors(`<domain><devices><shmem name="extra"><size unit="MiB">4</size></shmem></devices></domain>`) != nil {
		t.Fatal("omitted msi was marked")
	}
	if shmemsWithoutMSIVectors(`<domain><devices><shmem name="extra"><msi ioeventfd="on"></msi></shmem></devices></domain>`) != nil {
		t.Fatal("omitted vectors was marked")
	}
	for _, value := range []string{"0", "1", "16", " 32 "} {
		if shmemsWithoutMSIVectors(`<domain><devices><shmem name="extra"><msi vectors="`+value+`"></msi></shmem></devices></domain>`) != nil {
			t.Fatalf("usable vectors %q was marked", value)
		}
	}
	blank := shmemsWithoutMSIVectors(`<domain><devices><shmem name="doorbell"><msi vectors=""></msi></shmem></devices></domain>`)
	if len(blank) != 1 || blank[0].Name != "doorbell" {
		t.Fatalf("blank vectors = %+v", blank)
	}
	padded := shmemsWithoutMSIVectors(`<domain><devices><shmem name=" extra "><msi vectors="  "></msi></shmem></devices></domain>`)
	if len(padded) != 1 || padded[0].Name != "extra" {
		t.Fatalf("padded vectors = %+v", padded)
	}
	other := shmemsWithoutMSIVectors(`<domain><devices><shmem name="extra"><msi vectors="many"></msi></shmem></devices></domain>`)
	if len(other) != 1 || other[0].Name != "extra" {
		t.Fatalf("non integer vectors = %+v", other)
	}
	negative := shmemsWithoutMSIVectors(`<domain><devices><shmem name="extra"><msi vectors="-1"></msi></shmem></devices></domain>`)
	if len(negative) != 1 || negative[0].Name != "extra" {
		t.Fatalf("negative vectors = %+v", negative)
	}
	unnamed := shmemsWithoutMSIVectors(`<domain><devices><shmem><msi vectors="1.5"></msi></shmem></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Name != "" {
		t.Fatalf("unnamed = %+v", unnamed)
	}
	mixed := shmemsWithoutMSIVectors(`<domain><devices><shmem name="ok"><msi vectors="2" ioeventfd="on"></msi></shmem><shmem name="bad"><msi vectors="default"></msi></shmem><shmem name="plain"><size unit="MiB">4</size></shmem></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Name != "bad" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if shmemsWithoutMSIVectors(`<domain><devices><shmem name="extra"><size unit="MiB">4</size></shmem></devices></domain>`) != nil {
		t.Fatal("size was treated as a vector count")
	}
	if shmemsWithoutMSIVectors(`<domain><devices><shmem name="extra"><server><msi vectors="bad"></msi></server></shmem></devices></domain>`) != nil {
		t.Fatal("nested vectors was marked")
	}
	if shmemsWithoutMSIVectors(`<domain><devices><interface type="network"><driver queues="bad"></driver></interface></devices></domain>`) != nil {
		t.Fatal("another device was marked as shared memory")
	}
	if shmemsWithoutMSIVectors(`<domain><shmem name="extra"><msi vectors="bad"></msi></shmem></domain>`) != nil {
		t.Fatal("shmem outside devices was marked")
	}
	if shmemsWithoutMSIVectors("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if shmemsWithoutMSIVectors("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingShmemMSIVectors(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingShmemMSIVectors": []missingShmemMSIVectors{{Name: "doorbell"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemmsivectors", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明共享内存 MSI 向量数", "vectors", "不改共享内存", "data-tip", "没有写明共享内存大小", "doorbell", "未写名称"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"default", "many", "vectors=\"bad\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a vectors value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemmsivectors", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些共享内存已填写 msi vectors") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "共享内存 MSI 向量数已填写，没有填写 vectors，没有共享内存，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
