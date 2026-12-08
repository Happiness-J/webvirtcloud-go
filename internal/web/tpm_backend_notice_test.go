package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTPMsWithoutBackend(t *testing.T) {
	if tpmsWithoutBackend(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a TPM was marked")
	}
	if !tpmsWithoutBackend(`<domain><devices><tpm model="tpm-crb"></tpm></devices></domain>`) {
		t.Fatal("TPM without a backend was not marked")
	}
	if !tpmsWithoutBackend(`<domain><devices><tpm model="tpm-tis"><backend type="  "/></tpm></devices></domain>`) {
		t.Fatal("blank backend type was not marked")
	}
	if !tpmsWithoutBackend(`<domain><devices><tpm model="tpm-crb"><backend type="other"/></tpm></devices></domain>`) {
		t.Fatal("unknown backend type was not marked")
	}
	for _, kind := range []string{"passthrough", "emulator", "external"} {
		if tpmsWithoutBackend(`<domain><devices><tpm model="tpm-crb"><backend type="` + kind + `"/></tpm></devices></domain>`) {
			t.Fatalf("%s was marked", kind)
		}
	}
	if !tpmsWithoutBackend(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"/></tpm><tpm model="tpm-tis"></tpm></devices></domain>`) {
		t.Fatal("one unset backend among known backends was not marked")
	}
	if tpmsWithoutBackend(`<domain><devices><rng model="virtio"><backend model="random"/></rng></devices></domain>`) {
		t.Fatal("RNG without a TPM was marked")
	}
	if tpmsWithoutBackend("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if tpmsWithoutBackend("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingTPMBackend(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTPMBackend": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmbackend", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明可信平台模块后端", "backend", "emulator", "不改设备", "data-tip", "没有写明可信平台模块型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmbackend", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有可信平台模块，但没有把 backend") {
		t.Fatal("empty data rendered the missing notice")
	}
}
