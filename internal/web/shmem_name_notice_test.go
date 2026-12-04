package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestShmemsWithoutName(t *testing.T) {
	if shmemsWithoutName(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without shared memory was marked")
	}
	if !shmemsWithoutName(`<domain><devices><shmem></shmem></devices></domain>`) {
		t.Fatal("shmem without a name was not marked")
	}
	if !shmemsWithoutName(`<domain><devices><shmem name="  "></shmem></devices></domain>`) {
		t.Fatal("blank name was not marked")
	}
	if shmemsWithoutName(`<domain><devices><shmem name="ivshmem"></shmem></devices></domain>`) {
		t.Fatal("named shmem was marked")
	}
	if !shmemsWithoutName(`<domain><devices><shmem name="ivshmem"></shmem><shmem></shmem></devices></domain>`) {
		t.Fatal("one unnamed shmem was not marked")
	}
	if shmemsWithoutName(`<domain><memoryBacking><source type="memfd"></source></memoryBacking></domain>`) {
		t.Fatal("memory source without shared memory was marked")
	}
	if shmemsWithoutName("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if shmemsWithoutName("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingShmemName(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingShmemName": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemname", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明共享内存名称", "shmem", "name", "不改内存", "data-tip", "没有写明内存来源"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemname", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有共享内存") {
		t.Fatal("empty data rendered the missing notice")
	}
}
