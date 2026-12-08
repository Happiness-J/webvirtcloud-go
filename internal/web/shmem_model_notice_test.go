package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestShmemsWithoutModel(t *testing.T) {
	if shmemsWithoutModel(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without shared memory was marked")
	}
	if !shmemsWithoutModel(`<domain><devices><shmem name="ivshmem"></shmem></devices></domain>`) {
		t.Fatal("shared memory without a model was not marked")
	}
	if !shmemsWithoutModel(`<domain><devices><shmem name="ivshmem"><model type="  "/></shmem></devices></domain>`) {
		t.Fatal("blank model was not marked")
	}
	if !shmemsWithoutModel(`<domain><devices><shmem name="ivshmem"><model type="other"/></shmem></devices></domain>`) {
		t.Fatal("unknown model was not marked")
	}
	for _, kind := range []string{"ivshmem", "ivshmem-plain", "ivshmem-doorbell"} {
		if shmemsWithoutModel(`<domain><devices><shmem name="ivshmem"><model type="` + kind + `"/></shmem></devices></domain>`) {
			t.Fatalf("%s was marked", kind)
		}
	}
	if !shmemsWithoutModel(`<domain><devices><shmem name="ivshmem"><model type="ivshmem-plain"/></shmem><shmem name="extra"></shmem></devices></domain>`) {
		t.Fatal("one unset model among known models was not marked")
	}
	if shmemsWithoutModel(`<domain><devices><shmem><model type="ivshmem"/></shmem></devices></domain>`) {
		t.Fatal("known model without a name was marked")
	}
	if shmemsWithoutModel(`<domain><memoryBacking><source type="memfd"></source></memoryBacking></domain>`) {
		t.Fatal("memory source without shared memory was marked")
	}
	if shmemsWithoutModel("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if shmemsWithoutModel("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingShmemModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingShmemModel": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemmodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明共享内存型号", "model", "ivshmem-plain", "ivshmem-doorbell", "不改内存", "data-tip", "没有写明共享内存名称"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingshmemmodel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有共享内存，但没有把 model") {
		t.Fatal("empty data rendered the missing notice")
	}
}
