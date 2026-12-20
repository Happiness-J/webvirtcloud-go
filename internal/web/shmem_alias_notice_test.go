package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestShmemsWithoutAlias(t *testing.T) {
	if shmemsWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without shared memory was marked")
	}
	if shmemsWithoutAlias(`<domain><devices><shmem name="extra"><size unit="MiB">4</size></shmem></devices></domain>`) != nil {
		t.Fatal("omitted alias was marked")
	}
	for _, value := range []string{"shmem0", "ua-shmem", "shmem.0", "shmem_1"} {
		if shmemsWithoutAlias(`<domain><devices><shmem name="extra"><alias name="`+value+`"></alias></shmem></devices></domain>`) != nil {
			t.Fatalf("usable alias %q was marked", value)
		}
	}
	blank := shmemsWithoutAlias(`<domain><devices><shmem name="doorbell"><alias name=""></alias></shmem></devices></domain>`)
	if len(blank) != 1 || blank[0].Name != "doorbell" {
		t.Fatalf("blank alias = %+v", blank)
	}
	missingName := shmemsWithoutAlias(`<domain><devices><shmem name="extra"><alias></alias></shmem></devices></domain>`)
	if len(missingName) != 1 || missingName[0].Name != "extra" {
		t.Fatalf("missing alias name = %+v", missingName)
	}
	padded := shmemsWithoutAlias(`<domain><devices><shmem name=" extra "><alias name=" shmem0 "></alias></shmem></devices></domain>`)
	if len(padded) != 1 || padded[0].Name != "extra" {
		t.Fatalf("padded alias = %+v", padded)
	}
	spaced := shmemsWithoutAlias(`<domain><devices><shmem name="extra"><alias name="shmem 0"></alias></shmem></devices></domain>`)
	if len(spaced) != 1 || spaced[0].Name != "extra" {
		t.Fatalf("spaced alias = %+v", spaced)
	}
	slash := shmemsWithoutAlias(`<domain><devices><shmem name="extra"><alias name="shmem/0"></alias></shmem></devices></domain>`)
	if len(slash) != 1 || slash[0].Name != "extra" {
		t.Fatalf("slash alias = %+v", slash)
	}
	unnamed := shmemsWithoutAlias(`<domain><devices><shmem><alias name=""></alias></shmem></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Name != "" {
		t.Fatalf("unnamed shmem = %+v", unnamed)
	}
	mixed := shmemsWithoutAlias(`<domain><devices><shmem name="ok"><alias name="shmem0"></alias></shmem><shmem name="bad"><alias name=""></alias></shmem><shmem name="plain"><size unit="MiB">4</size></shmem></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Name != "bad" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if shmemsWithoutAlias(`<domain><devices><shmem name="extra"><model type="ivshmem-plain"></model></shmem></devices></domain>`) != nil {
		t.Fatal("name or model was treated as an alias")
	}
	if shmemsWithoutAlias(`<domain><devices><shmem name="extra"><server><alias name=""></alias></server></shmem></devices></domain>`) != nil {
		t.Fatal("nested alias was treated as the shared-memory alias")
	}
	if shmemsWithoutAlias(`<domain><devices><rng model="virtio"><alias name=""></alias></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as shared memory")
	}
	if shmemsWithoutAlias(`<domain><shmem name="extra"><alias name=""></alias></shmem></domain>`) != nil {
		t.Fatal("shmem outside devices was marked")
	}
	if shmemsWithoutAlias("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if shmemsWithoutAlias("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingShmemAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingShmemAliases": []missingShmemAlias{{Name: "doorbell"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemalias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明共享内存别名", "alias", "不改设备", "data-tip", "没有写明共享内存名称", "doorbell", "未写名称", "不显示别名"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"ua-secret", "shmem/0", "name=\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an alias via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemalias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些共享内存已填写 alias") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "共享内存别名已由字母、数字、下划线、连字符或点组成，没有填写 alias，没有共享内存，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
