package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTPMsWithoutModel(t *testing.T) {
	if tpmsWithoutModel(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a TPM was marked")
	}
	if !tpmsWithoutModel(`<domain><devices><tpm><backend type="emulator"/></tpm></devices></domain>`) {
		t.Fatal("TPM without a model was not marked")
	}
	if !tpmsWithoutModel(`<domain><devices><tpm model="other"></tpm></devices></domain>`) {
		t.Fatal("unknown model was not marked")
	}
	for _, model := range []string{"tpm-tis", "tpm-crb", "tpm-spapr", "spapr-tpm-proxy"} {
		if tpmsWithoutModel(`<domain><devices><tpm model="` + model + `"><backend type="emulator"/></tpm></devices></domain>`) {
			t.Fatalf("%s was marked", model)
		}
	}
	if tpmsWithoutModel(`<domain><devices><rng model="virtio"><backend model="random"/></rng></devices></domain>`) {
		t.Fatal("RNG without a TPM was marked")
	}
	if tpmsWithoutModel("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if tpmsWithoutModel("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingTPMModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTPMModel": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmmodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明可信平台模块型号", "model", "tpm-crb", "不改设备", "data-tip", "没有写明随机数设备后端"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmmodel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有可信平台模块") {
		t.Fatal("empty data rendered the missing notice")
	}
}
