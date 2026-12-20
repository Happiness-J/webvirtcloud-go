package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTPMsWithoutAlias(t *testing.T) {
	if tpmsWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a TPM device was marked")
	}
	if tpmsWithoutAlias(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" version="2.0"/></tpm></devices></domain>`) != nil {
		t.Fatal("omitted alias was marked")
	}
	for _, value := range []string{"tpm0", "ua-tpm", "tpm.0", "tpm_1"} {
		if tpmsWithoutAlias(`<domain><devices><tpm model="tpm-crb"><alias name="`+value+`"></alias></tpm></devices></domain>`) != nil {
			t.Fatalf("usable alias %q was marked", value)
		}
	}
	blank := tpmsWithoutAlias(`<domain><devices><tpm model="tpm-crb"><alias name=""></alias></tpm></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "tpm-crb" {
		t.Fatalf("blank alias = %+v", blank)
	}
	missingName := tpmsWithoutAlias(`<domain><devices><tpm model="tpm-tis"><alias></alias></tpm></devices></domain>`)
	if len(missingName) != 1 || missingName[0].Model != "tpm-tis" {
		t.Fatalf("missing alias name = %+v", missingName)
	}
	padded := tpmsWithoutAlias(`<domain><devices><tpm model="tpm-crb"><alias name=" tpm0 "></alias></tpm></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "tpm-crb" {
		t.Fatalf("padded alias = %+v", padded)
	}
	spaced := tpmsWithoutAlias(`<domain><devices><tpm model="tpm-crb"><alias name="tpm 0"></alias></tpm></devices></domain>`)
	if len(spaced) != 1 || spaced[0].Model != "tpm-crb" {
		t.Fatalf("spaced alias = %+v", spaced)
	}
	slash := tpmsWithoutAlias(`<domain><devices><tpm model="tpm-crb"><alias name="tpm/0"></alias></tpm></devices></domain>`)
	if len(slash) != 1 || slash[0].Model != "tpm-crb" {
		t.Fatalf("slash alias = %+v", slash)
	}
	unnamed := tpmsWithoutAlias(`<domain><devices><tpm><alias name=""></alias></tpm></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed tpm = %+v", unnamed)
	}
	mixed := tpmsWithoutAlias(`<domain><devices><tpm model="tpm-crb"><alias name="tpm0"></alias></tpm><tpm model="tpm-tis"><alias name=""></alias></tpm><tpm model="tpm-crb"></tpm></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "tpm-tis" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if tpmsWithoutAlias(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("model or backend was treated as an alias")
	}
	if tpmsWithoutAlias(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><alias name=""></alias></backend></tpm></devices></domain>`) != nil {
		t.Fatal("nested alias was treated as the tpm alias")
	}
	if tpmsWithoutAlias(`<domain><devices><rng model="virtio"><alias name=""></alias></rng></devices></domain>`) != nil {
		t.Fatal("rng was marked as a tpm")
	}
	if tpmsWithoutAlias(`<domain><tpm model="tpm-crb"><alias name=""></alias></tpm></domain>`) != nil {
		t.Fatal("tpm outside devices was marked")
	}
	if tpmsWithoutAlias("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if tpmsWithoutAlias("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingTPMAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTPMAliases": []missingTPMAlias{{Model: "tpm-crb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmalias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明可信平台模块别名", "alias", "不改设备", "data-tip", "没有写明可信平台模块型号", "tpm-crb", "未写型号", "不显示别名"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"ua-secret", "tpm/0", "name=\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an alias via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmalias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些可信平台模块已填写 alias") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "可信平台模块别名已由字母、数字、下划线、连字符或点组成，没有填写 alias，没有可信平台模块，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
