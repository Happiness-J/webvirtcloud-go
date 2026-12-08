package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestShmemsWithoutRole(t *testing.T) {
	if shmemsWithoutRole(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without shared memory was marked")
	}
	if !shmemsWithoutRole(`<domain><devices><shmem name="ivshmem"><model type="ivshmem-plain"/></shmem></devices></domain>`) {
		t.Fatal("shared memory without a role was not marked")
	}
	if !shmemsWithoutRole(`<domain><devices><shmem name="ivshmem" role="  "></shmem></devices></domain>`) {
		t.Fatal("blank role was not marked")
	}
	if !shmemsWithoutRole(`<domain><devices><shmem name="ivshmem" role="other"></shmem></devices></domain>`) {
		t.Fatal("unknown role was not marked")
	}
	for _, role := range []string{"master", "peer"} {
		if shmemsWithoutRole(`<domain><devices><shmem name="ivshmem" role="` + role + `"><model type="ivshmem-plain"/></shmem></devices></domain>`) {
			t.Fatalf("%s was marked", role)
		}
	}
	if !shmemsWithoutRole(`<domain><devices><shmem name="ivshmem" role="master"></shmem><shmem name="extra"></shmem></devices></domain>`) {
		t.Fatal("one unset role among known roles was not marked")
	}
	if shmemsWithoutRole(`<domain><devices><shmem role="peer"></shmem></devices></domain>`) {
		t.Fatal("known role without a name was marked")
	}
	if shmemsWithoutRole(`<domain><memoryBacking><source type="memfd"></source></memoryBacking></domain>`) {
		t.Fatal("memory source without shared memory was marked")
	}
	if shmemsWithoutRole("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if shmemsWithoutRole("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingShmemRole(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingShmemRole": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemrole", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明共享内存角色", "role", "master", "peer", "不改内存", "data-tip", "没有写明共享内存型号", "没有写明共享内存名称"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemrole", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有共享内存，但没有把 role") {
		t.Fatal("empty data rendered the missing notice")
	}
}
