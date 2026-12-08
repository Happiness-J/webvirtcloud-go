package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestShmemsWithoutSize(t *testing.T) {
	if shmemsWithoutSize(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without shared memory was marked")
	}
	missing := shmemsWithoutSize(`<domain><devices><shmem name="ivshmem" role="master"><model type="ivshmem-plain"/></shmem></devices></domain>`)
	if len(missing) != 1 || missing[0].Name != "ivshmem" {
		t.Fatal("shared memory without a size was not marked")
	}
	blank := shmemsWithoutSize(`<domain><devices><shmem name="extra"><size unit="M">  </size></shmem></devices></domain>`)
	if len(blank) != 1 || blank[0].Name != "extra" {
		t.Fatal("blank size was not marked")
	}
	unnamed := shmemsWithoutSize(`<domain><devices><shmem></shmem></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Name != "" {
		t.Fatal("unnamed shared memory without a size was not marked")
	}
	if shmemsWithoutSize(`<domain><devices><shmem name="ivshmem"><size unit="M">4</size></shmem></devices></domain>`) != nil {
		t.Fatal("shared memory with a size was marked")
	}
	mixed := shmemsWithoutSize(`<domain><devices><shmem name="ivshmem"><size unit="M">4</size></shmem><shmem name="extra" role="peer"></shmem></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Name != "extra" {
		t.Fatal("one unset size among sized regions was not marked")
	}
	if shmemsWithoutSize(`<domain><memoryBacking><source type="memfd"></source></memoryBacking></domain>`) != nil {
		t.Fatal("memory backing source was marked")
	}
	if shmemsWithoutSize("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if shmemsWithoutSize("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingShmemSize(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingShmemSizes": []missingShmemSize{{Name: "ivshmem"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemsize", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明共享内存大小", "size", "不改内存", "data-tip", "没有写明共享内存名称", "没有写明共享内存型号", "没有写明共享内存角色", "ivshmem", "未写名称"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemsize", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些共享内存没有填写 size") {
		t.Fatal("empty data rendered the missing notice")
	}
}
