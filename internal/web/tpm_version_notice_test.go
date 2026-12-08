package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTPMsWithoutVersion(t *testing.T) {
	if tpmsWithoutVersion(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a TPM was marked")
	}
	if !tpmsWithoutVersion(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"></backend></tpm></devices></domain>`) {
		t.Fatal("TPM without a version was not marked")
	}
	if !tpmsWithoutVersion(`<domain><devices><tpm model="tpm-tis"><backend type="emulator" version="  "></backend></tpm></devices></domain>`) {
		t.Fatal("blank version was not marked")
	}
	if !tpmsWithoutVersion(`<domain><devices><tpm model="tpm-crb"><backend type="passthrough" version="other"></backend></tpm></devices></domain>`) {
		t.Fatal("unknown version was not marked")
	}
	for _, version := range []string{"1.2", "2.0"} {
		if tpmsWithoutVersion(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" version="` + version + `"></backend></tpm></devices></domain>`) {
			t.Fatalf("%s was marked", version)
		}
	}
	if !tpmsWithoutVersion(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" version="2.0"></backend></tpm><tpm model="tpm-tis"><backend type="external"></backend></tpm></devices></domain>`) {
		t.Fatal("one unset version among known versions was not marked")
	}
	if tpmsWithoutVersion(`<domain><devices><tpm><backend version="2.0"></backend></tpm></devices></domain>`) {
		t.Fatal("known version without a model was marked")
	}
	if tpmsWithoutVersion(`<domain><devices><rng model="virtio"><backend model="random"></backend></rng></devices></domain>`) {
		t.Fatal("RNG backend was marked")
	}
	if tpmsWithoutVersion("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if tpmsWithoutVersion("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingTPMVersion(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTPMVersion": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmversion", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明可信平台模块版本", "version", "1.2", "2.0", "不改设备", "data-tip", "没有写明可信平台模块型号", "没有写明可信平台模块后端"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmversion", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有可信平台模块，但没有把 backend version") {
		t.Fatal("empty data rendered the missing notice")
	}
}
