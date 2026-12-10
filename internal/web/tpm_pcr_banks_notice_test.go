package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTPMsWithoutPCRBanks(t *testing.T) {
	if tpmsWithoutPCRBanks(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a TPM was marked")
	}
	if tpmsWithoutPCRBanks(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" version="2.0"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("omitted active_pcr_banks was marked")
	}
	if tpmsWithoutPCRBanks(`<domain><devices><tpm model="tpm-tis"><backend type="emulator"><active_pcr_banks><sha256/></active_pcr_banks></backend></tpm></devices></domain>`) != nil {
		t.Fatal("sha256 bank was marked")
	}
	if tpmsWithoutPCRBanks(`<domain><devices><tpm model="tpm-crb"><backend type=" EMULATOR "><active_pcr_banks><sha1/>< SHA512 /></active_pcr_banks></backend></tpm></devices></domain>`) != nil {
		t.Fatal("padded banks were marked")
	}
	if tpmsWithoutPCRBanks(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><active_pcr_banks><sha384/></active_pcr_banks></backend></tpm></devices></domain>`) != nil {
		t.Fatal("sha384 bank was marked")
	}
	if got := tpmsWithoutPCRBanks(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><active_pcr_banks></active_pcr_banks></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("empty banks: %+v", got)
	}
	if got := tpmsWithoutPCRBanks(`<domain><devices><tpm model="tpm-tis"><backend type="emulator"><active_pcr_banks>   </active_pcr_banks></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("whitespace banks: %+v", got)
	}
	if got := tpmsWithoutPCRBanks(`<domain><devices><tpm><backend type="emulator"><active_pcr_banks><sm3_256/></active_pcr_banks></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "" {
		t.Fatalf("unknown bank without model: %+v", got)
	}
	if got := tpmsWithoutPCRBanks(`<domain><devices><tpm model="tpm-spapr"><backend type="emulator"><active_pcr_banks><sha3_256/></active_pcr_banks></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-spapr" {
		t.Fatalf("sha3 bank: %+v", got)
	}
	if got := tpmsWithoutPCRBanks(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><active_pcr_banks><sha256/></active_pcr_banks></backend></tpm><tpm model="tpm-tis"><backend type="emulator"><active_pcr_banks></active_pcr_banks></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("mixed banks: %+v", got)
	}
	if tpmsWithoutPCRBanks(`<domain><devices><tpm model="tpm-crb"><backend type="passthrough"><active_pcr_banks></active_pcr_banks></backend></tpm></devices></domain>`) != nil {
		t.Fatal("banks on passthrough were marked")
	}
	if tpmsWithoutPCRBanks(`<domain><devices><tpm model="tpm-crb"><backend type="external"><active_pcr_banks><sm3_256/></active_pcr_banks></backend></tpm></devices></domain>`) != nil {
		t.Fatal("banks on external were marked")
	}
	if tpmsWithoutPCRBanks(`<domain><devices><tpm model="tpm-crb" active_pcr_banks=""><backend type="emulator"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("attribute on the tpm element was marked")
	}
	if tpmsWithoutPCRBanks(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><encryption><active_pcr_banks></active_pcr_banks></encryption></backend></tpm></devices></domain>`) != nil {
		t.Fatal("banks nested under encryption were marked")
	}
	if got := tpmsWithoutPCRBanks(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><active_pcr_banks sha256=""></active_pcr_banks></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("bank name as an attribute: %+v", got)
	}
	if tpmsWithoutPCRBanks(`<domain><devices><rng model="virtio"><backend model="random"><active_pcr_banks></active_pcr_banks></backend></rng></devices></domain>`) != nil {
		t.Fatal("RNG backend was marked")
	}
	if tpmsWithoutPCRBanks("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if tpmsWithoutPCRBanks("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingTPMPCRBanks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTPMPCRBanks": []missingTPMPCRBanks{{Model: "tpm-crb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmpcrbanks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明可信平台模块 PCR 库", "active_pcr_banks", "sha256", "不改设备", "data-tip", "没有写明可信平台模块版本", "tpm-crb", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"sm3_256", "/var/lib"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a bank value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmpcrbanks", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些模拟器可信平台模块已填写 active_pcr_banks") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "PCR 库已包含 sha1、sha256、sha384 或 sha512，没有填写 active_pcr_banks 的模拟器可信平台模块，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
