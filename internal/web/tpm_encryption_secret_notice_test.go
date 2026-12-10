package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTPMsWithoutEncryptionSecret(t *testing.T) {
	valid := "123e4567-e89b-12d3-a456-426614174000"
	compact := "123e4567e89b12d3a456426614174000"
	if tpmsWithoutEncryptionSecret(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a TPM was marked")
	}
	if tpmsWithoutEncryptionSecret(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" version="2.0"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("omitted encryption was marked")
	}
	if tpmsWithoutEncryptionSecret(`<domain><devices><tpm model="tpm-tis"><backend type="emulator"><encryption></encryption></backend></tpm></devices></domain>`) != nil {
		t.Fatal("omitted secret was marked")
	}
	if tpmsWithoutEncryptionSecret(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><encryption secret="`+valid+`"></encryption></backend></tpm></devices></domain>`) != nil {
		t.Fatal("hyphenated secret was marked")
	}
	if tpmsWithoutEncryptionSecret(`<domain><devices><tpm model="tpm-crb"><backend type=" EMULATOR "><encryption secret=" `+compact+` "></encryption></backend></tpm></devices></domain>`) != nil {
		t.Fatal("padded compact secret was marked")
	}
	if got := tpmsWithoutEncryptionSecret(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><encryption secret=""></encryption></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("blank secret: %+v", got)
	}
	if got := tpmsWithoutEncryptionSecret(`<domain><devices><tpm model="tpm-tis"><backend type="emulator"><encryption secret="  "></encryption></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("whitespace secret: %+v", got)
	}
	if got := tpmsWithoutEncryptionSecret(`<domain><devices><tpm><backend type="emulator"><encryption secret="not-a-uuid"></encryption></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "" {
		t.Fatalf("unknown secret without model: %+v", got)
	}
	if got := tpmsWithoutEncryptionSecret(`<domain><devices><tpm model="tpm-spapr"><backend type="emulator"><encryption secret="123e4567-e89b-12d3-a456"></encryption></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-spapr" {
		t.Fatalf("short secret: %+v", got)
	}
	if got := tpmsWithoutEncryptionSecret(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><encryption secret="` + valid + `"></encryption></backend></tpm><tpm model="tpm-tis"><backend type="emulator"><encryption secret=""></encryption></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("mixed secrets: %+v", got)
	}
	if tpmsWithoutEncryptionSecret(`<domain><devices><tpm model="tpm-crb"><backend type="passthrough"><encryption secret=""></encryption></backend></tpm></devices></domain>`) != nil {
		t.Fatal("secret on passthrough was marked")
	}
	if tpmsWithoutEncryptionSecret(`<domain><devices><tpm model="tpm-crb"><backend type="external"><encryption secret="maybe"></encryption></backend></tpm></devices></domain>`) != nil {
		t.Fatal("secret on external was marked")
	}
	if tpmsWithoutEncryptionSecret(`<domain><devices><tpm model="tpm-crb" secret=""><backend type="emulator"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("secret on the tpm element was marked")
	}
	if tpmsWithoutEncryptionSecret(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" secret=""><profile></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("secret on the backend was marked")
	}
	if tpmsWithoutEncryptionSecret(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><encryption secret="`+valid+`"><secret></secret></encryption></backend></tpm></devices></domain>`) != nil {
		t.Fatal("nested secret element was marked")
	}
	if tpmsWithoutEncryptionSecret(`<domain><devices><rng model="virtio"><backend model="random"><encryption secret=""></encryption></backend></rng></devices></domain>`) != nil {
		t.Fatal("RNG backend was marked")
	}
	if tpmsWithoutEncryptionSecret("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if tpmsWithoutEncryptionSecret("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingTPMEncryptionSecret(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTPMEncryptionSecrets": []missingTPMEncryptionSecret{{Model: "tpm-crb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmencryptionsecret", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明可信平台模块加密密钥", "encryption secret", "不改设备", "data-tip", "没有写明可信平台模块版本", "tpm-crb", "未写型号", "不显示密钥内容"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{`secret=""`, "123e4567", "/var/lib"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a secret via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmencryptionsecret", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些模拟器可信平台模块已填写 encryption secret") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "加密密钥已写成 UUID，没有填写 secret 的模拟器可信平台模块，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
