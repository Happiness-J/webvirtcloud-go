package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTPMsWithoutAddress(t *testing.T) {
	if tpmsWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a TPM was marked")
	}
	missing := tpmsWithoutAddress(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" version="2.0"/></tpm></devices></domain>`)
	if len(missing) != 1 || missing[0].Model != "tpm-crb" {
		t.Fatal("tpm without an address type was not marked")
	}
	blank := tpmsWithoutAddress(`<domain><devices><tpm model="tpm-tis"><address type="  "></address></tpm></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "tpm-tis" {
		t.Fatal("blank address type was not marked")
	}
	unnamed := tpmsWithoutAddress(`<domain><devices><tpm></tpm></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatal("tpm without a model or address was not marked")
	}
	if tpmsWithoutAddress(`<domain><devices><tpm model="tpm-tis"><backend type="emulator" version="2.0"/><address type="tpm"/></tpm></devices></domain>`) != nil {
		t.Fatal("tpm with an address type was marked")
	}
	mixed := tpmsWithoutAddress(`<domain><devices><tpm model="tpm-tis"><address type="tpm"></address></tpm><tpm model="tpm-crb"></tpm></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "tpm-crb" {
		t.Fatal("one unset address among addressed modules was not marked")
	}
	if tpmsWithoutAddress(`<domain><devices><rng model="virtio"></rng></devices></domain>`) != nil {
		t.Fatal("rng device was marked as a TPM")
	}
	if tpmsWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if tpmsWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingTPMAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTPMAddresses": []missingTPMAddress{{Model: "tpm-crb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明可信平台模块地址", "address type", "不改模块", "data-tip", "没有写明可信平台模块型号", "tpm-crb", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些可信平台模块没有填写 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
