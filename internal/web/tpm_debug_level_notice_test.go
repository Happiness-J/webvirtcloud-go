package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTPMsWithoutDebugLevel(t *testing.T) {
	if tpmsWithoutDebugLevel(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a TPM was marked")
	}
	if tpmsWithoutDebugLevel(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" version="2.0"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("omitted debug was marked")
	}
	if tpmsWithoutDebugLevel(`<domain><devices><tpm model="tpm-tis"><backend type=" EMULATOR " debug="0"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("zero debug was marked")
	}
	if tpmsWithoutDebugLevel(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" debug="255"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("255 debug was marked")
	}
	if tpmsWithoutDebugLevel(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" debug=" 42 "></backend></tpm></devices></domain>`) != nil {
		t.Fatal("padded integer debug was marked")
	}
	if tpmsWithoutDebugLevel(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" debug="0xFF"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("hex debug was marked")
	}
	if got := tpmsWithoutDebugLevel(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" debug=""></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("blank debug: %+v", got)
	}
	if got := tpmsWithoutDebugLevel(`<domain><devices><tpm model="tpm-tis"><backend type="emulator" debug="  "></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("whitespace debug: %+v", got)
	}
	if got := tpmsWithoutDebugLevel(`<domain><devices><tpm><backend type="emulator" debug="high"></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "" {
		t.Fatalf("non-integer debug without model: %+v", got)
	}
	if got := tpmsWithoutDebugLevel(`<domain><devices><tpm model="tpm-spapr"><backend type="emulator" debug="256"></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-spapr" {
		t.Fatalf("debug above 255: %+v", got)
	}
	if got := tpmsWithoutDebugLevel(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" debug="-1"></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("negative debug: %+v", got)
	}
	if got := tpmsWithoutDebugLevel(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" debug="1.5"></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("fractional debug: %+v", got)
	}
	if got := tpmsWithoutDebugLevel(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" debug="0"></backend></tpm><tpm model="tpm-tis"><backend type="emulator" debug=""></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("mixed debug: %+v", got)
	}
	if tpmsWithoutDebugLevel(`<domain><devices><tpm model="tpm-crb"><backend type="passthrough" debug=""></backend></tpm></devices></domain>`) != nil {
		t.Fatal("debug on passthrough was marked")
	}
	if tpmsWithoutDebugLevel(`<domain><devices><tpm model="tpm-crb"><backend type="external" debug="high"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("debug on external was marked")
	}
	if tpmsWithoutDebugLevel(`<domain><devices><tpm model="tpm-crb" debug=""><backend type="emulator"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("debug on the tpm element was marked")
	}
	if tpmsWithoutDebugLevel(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><encryption debug=""/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("debug on encryption was marked")
	}
	if tpmsWithoutDebugLevel(`<domain><devices><rng model="virtio"><backend model="random" debug=""></backend></rng></devices></domain>`) != nil {
		t.Fatal("RNG backend was marked")
	}
	if tpmsWithoutDebugLevel("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if tpmsWithoutDebugLevel("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingTPMDebugLevel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTPMDebugLevels": []missingTPMDebugLevel{{Model: "tpm-crb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmdebuglevel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明可信平台模块调试级别", "debug", "0 到 255", "不改设备", "data-tip", "没有写明可信平台模块版本", "tpm-crb", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"high", `debug=""`, "/var/lib"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a debug value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmdebuglevel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些模拟器可信平台模块已填写 debug") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "调试级别已写成 0 到 255 的整数，没有填写 debug 的模拟器可信平台模块，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
