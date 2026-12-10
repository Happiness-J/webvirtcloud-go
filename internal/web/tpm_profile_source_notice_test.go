package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTPMsWithoutProfileSource(t *testing.T) {
	if tpmsWithoutProfileSource(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a TPM was marked")
	}
	if tpmsWithoutProfileSource(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" version="2.0"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("omitted profile was marked")
	}
	if tpmsWithoutProfileSource(`<domain><devices><tpm model="tpm-tis"><backend type="emulator"><profile removeDisabled="check"></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("omitted source was marked")
	}
	if tpmsWithoutProfileSource(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><profile source="local:restricted"></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("named source was marked")
	}
	if tpmsWithoutProfileSource(`<domain><devices><tpm model="tpm-crb"><backend type=" EMULATOR "><profile source=" local:restricted "></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("padded source was marked")
	}
	if got := tpmsWithoutProfileSource(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><profile source=""></profile></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("blank source: %+v", got)
	}
	if got := tpmsWithoutProfileSource(`<domain><devices><tpm model="tpm-tis"><backend type="emulator"><profile source="  "></profile></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("whitespace source: %+v", got)
	}
	if got := tpmsWithoutProfileSource(`<domain><devices><tpm><backend type="emulator"><profile source=""></profile></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "" {
		t.Fatalf("blank source without model: %+v", got)
	}
	if got := tpmsWithoutProfileSource(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><profile source="local:restricted"></profile></backend></tpm><tpm model="tpm-tis"><backend type="emulator"><profile source=""></profile></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("mixed sources: %+v", got)
	}
	if tpmsWithoutProfileSource(`<domain><devices><tpm model="tpm-crb"><backend type="passthrough"><profile source=""></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("source on passthrough was marked")
	}
	if tpmsWithoutProfileSource(`<domain><devices><tpm model="tpm-crb"><backend type="external"><profile source="  "></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("source on external was marked")
	}
	if tpmsWithoutProfileSource(`<domain><devices><tpm model="tpm-crb" source=""><backend type="emulator"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("source on the tpm element was marked")
	}
	if tpmsWithoutProfileSource(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><encryption source=""/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("source on encryption was marked")
	}
	if tpmsWithoutProfileSource(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><profile source="local:restricted"><source></source></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("nested source element was marked")
	}
	if tpmsWithoutProfileSource(`<domain><devices><rng model="virtio"><backend model="random"><profile source=""></profile></backend></rng></devices></domain>`) != nil {
		t.Fatal("RNG backend was marked")
	}
	if tpmsWithoutProfileSource("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if tpmsWithoutProfileSource("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingTPMProfileSource(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTPMProfileSources": []missingTPMProfileSource{{Model: "tpm-crb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmprofilesource", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明可信平台模块配置来源", "profile source", "不改设备", "data-tip", "没有写明可信平台模块版本", "tpm-crb", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"local:restricted", `source=""`, "/var/lib"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a source value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmprofilesource", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些模拟器可信平台模块已填写 profile source") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "配置来源已写成非空配置名，没有填写 source 的模拟器可信平台模块，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
