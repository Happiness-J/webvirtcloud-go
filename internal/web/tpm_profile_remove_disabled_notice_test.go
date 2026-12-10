package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTPMsWithoutProfileRemoveDisabled(t *testing.T) {
	if tpmsWithoutProfileRemoveDisabled(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a TPM was marked")
	}
	if tpmsWithoutProfileRemoveDisabled(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" version="2.0"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("omitted profile was marked")
	}
	if tpmsWithoutProfileRemoveDisabled(`<domain><devices><tpm model="tpm-tis"><backend type="emulator"><profile name="default-v1"></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("omitted removeDisabled was marked")
	}
	if tpmsWithoutProfileRemoveDisabled(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><profile removeDisabled="check"></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("check removeDisabled was marked")
	}
	if tpmsWithoutProfileRemoveDisabled(`<domain><devices><tpm model="tpm-crb"><backend type=" EMULATOR "><profile removeDisabled=" FIPS-HOST "></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("padded fips-host was marked")
	}
	if got := tpmsWithoutProfileRemoveDisabled(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><profile removeDisabled=""></profile></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("blank removeDisabled: %+v", got)
	}
	if got := tpmsWithoutProfileRemoveDisabled(`<domain><devices><tpm model="tpm-tis"><backend type="emulator"><profile removeDisabled="  "></profile></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("whitespace removeDisabled: %+v", got)
	}
	if got := tpmsWithoutProfileRemoveDisabled(`<domain><devices><tpm><backend type="emulator"><profile removeDisabled="maybe"></profile></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "" {
		t.Fatalf("unknown removeDisabled without model: %+v", got)
	}
	if got := tpmsWithoutProfileRemoveDisabled(`<domain><devices><tpm model="tpm-spapr"><backend type="emulator"><profile removeDisabled="on"></profile></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-spapr" {
		t.Fatalf("on removeDisabled: %+v", got)
	}
	if got := tpmsWithoutProfileRemoveDisabled(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><profile removeDisabled="check"></profile></backend></tpm><tpm model="tpm-tis"><backend type="emulator"><profile removeDisabled=""></profile></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("mixed removeDisabled: %+v", got)
	}
	if tpmsWithoutProfileRemoveDisabled(`<domain><devices><tpm model="tpm-crb"><backend type="passthrough"><profile removeDisabled=""></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("removeDisabled on passthrough was marked")
	}
	if tpmsWithoutProfileRemoveDisabled(`<domain><devices><tpm model="tpm-crb"><backend type="external"><profile removeDisabled="maybe"></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("removeDisabled on external was marked")
	}
	if tpmsWithoutProfileRemoveDisabled(`<domain><devices><tpm model="tpm-crb" removeDisabled=""><backend type="emulator"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("removeDisabled on the tpm element was marked")
	}
	if tpmsWithoutProfileRemoveDisabled(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><encryption removeDisabled=""/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("removeDisabled on encryption was marked")
	}
	if tpmsWithoutProfileRemoveDisabled(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><profile removeDisabled="check"><removeDisabled></removeDisabled></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("nested removeDisabled element was marked")
	}
	if tpmsWithoutProfileRemoveDisabled(`<domain><devices><rng model="virtio"><backend model="random"><profile removeDisabled=""></profile></backend></rng></devices></domain>`) != nil {
		t.Fatal("RNG backend was marked")
	}
	if tpmsWithoutProfileRemoveDisabled("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if tpmsWithoutProfileRemoveDisabled("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingTPMProfileRemoveDisabled(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTPMProfileRemoveDisabled": []missingTPMProfileRemoveDisabled{{Model: "tpm-crb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmprofileremovedisabled", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明可信平台模块禁用算法", "removeDisabled", "不改设备", "data-tip", "没有写明可信平台模块版本", "tpm-crb", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{`removeDisabled=""`, "/var/lib"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a removeDisabled value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmprofileremovedisabled", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些模拟器可信平台模块已填写 profile removeDisabled") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "禁用算法已写成 check 或 fips-host，没有填写 removeDisabled 的模拟器可信平台模块，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
