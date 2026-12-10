package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTPMsWithoutPersistentState(t *testing.T) {
	if tpmsWithoutPersistentState(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a TPM was marked")
	}
	if tpmsWithoutPersistentState(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" version="2.0"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("omitted persistent_state was marked")
	}
	if tpmsWithoutPersistentState(`<domain><devices><tpm model="tpm-tis"><backend type=" EMULATOR " persistent_state="yes"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("yes persistent_state was marked")
	}
	if tpmsWithoutPersistentState(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" persistent_state="NO"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("no persistent_state was marked")
	}
	if got := tpmsWithoutPersistentState(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" persistent_state=""></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("blank persistent_state: %+v", got)
	}
	if got := tpmsWithoutPersistentState(`<domain><devices><tpm model="tpm-tis"><backend type="emulator" persistent_state="  "></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("whitespace persistent_state: %+v", got)
	}
	if got := tpmsWithoutPersistentState(`<domain><devices><tpm><backend type="emulator" persistent_state="maybe"></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "" {
		t.Fatalf("unknown persistent_state without model: %+v", got)
	}
	if got := tpmsWithoutPersistentState(`<domain><devices><tpm model="tpm-spapr"><backend type="emulator" persistent_state="on"></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-spapr" {
		t.Fatalf("on persistent_state: %+v", got)
	}
	if got := tpmsWithoutPersistentState(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" persistent_state="yes"></backend></tpm><tpm model="tpm-tis"><backend type="emulator" persistent_state=""></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("mixed persistent state: %+v", got)
	}
	if tpmsWithoutPersistentState(`<domain><devices><tpm model="tpm-crb"><backend type="passthrough" persistent_state=""></backend></tpm></devices></domain>`) != nil {
		t.Fatal("persistent_state on passthrough was marked")
	}
	if tpmsWithoutPersistentState(`<domain><devices><tpm model="tpm-crb"><backend type="external" persistent_state="maybe"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("persistent_state on external was marked")
	}
	if tpmsWithoutPersistentState(`<domain><devices><tpm model="tpm-crb" persistent_state=""><backend type="emulator"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("persistent_state on the tpm element was marked")
	}
	if tpmsWithoutPersistentState(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><encryption persistent_state=""/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("persistent_state on encryption was marked")
	}
	if tpmsWithoutPersistentState(`<domain><devices><rng model="virtio"><backend model="random" persistent_state=""></backend></rng></devices></domain>`) != nil {
		t.Fatal("RNG backend was marked")
	}
	if tpmsWithoutPersistentState("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if tpmsWithoutPersistentState("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingTPMPersistentState(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTPMPersistentStates": []missingTPMPersistentState{{Model: "tpm-crb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmpersistentstate", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明可信平台模块持久状态", "persistent_state", "不改设备", "data-tip", "没有写明可信平台模块版本", "yes", "no", "tpm-crb", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"maybe", `persistent_state=""`, "/var/lib"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a persistent state value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmpersistentstate", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些模拟器可信平台模块已填写 persistent_state") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "持久状态已写成 yes 或 no，没有填写 persistent_state 的模拟器可信平台模块，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
