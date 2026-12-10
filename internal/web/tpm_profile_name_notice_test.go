package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTPMsWithoutProfileName(t *testing.T) {
	if tpmsWithoutProfileName(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a TPM was marked")
	}
	if tpmsWithoutProfileName(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" version="2.0"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("omitted profile was marked")
	}
	if tpmsWithoutProfileName(`<domain><devices><tpm model="tpm-tis"><backend type="emulator"><profile removeDisabled="check"></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("omitted name was marked")
	}
	if tpmsWithoutProfileName(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><profile name="default-v1"></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("named name was marked")
	}
	if tpmsWithoutProfileName(`<domain><devices><tpm model="tpm-crb"><backend type=" EMULATOR "><profile name=" default-v1 "></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("padded name was marked")
	}
	if got := tpmsWithoutProfileName(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><profile name=""></profile></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("blank name: %+v", got)
	}
	if got := tpmsWithoutProfileName(`<domain><devices><tpm model="tpm-tis"><backend type="emulator"><profile name="  "></profile></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("whitespace name: %+v", got)
	}
	if got := tpmsWithoutProfileName(`<domain><devices><tpm><backend type="emulator"><profile name=""></profile></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "" {
		t.Fatalf("blank name without model: %+v", got)
	}
	if got := tpmsWithoutProfileName(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><profile name="default-v1"></profile></backend></tpm><tpm model="tpm-tis"><backend type="emulator"><profile name=""></profile></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("mixed names: %+v", got)
	}
	if tpmsWithoutProfileName(`<domain><devices><tpm model="tpm-crb"><backend type="passthrough"><profile name=""></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("name on passthrough was marked")
	}
	if tpmsWithoutProfileName(`<domain><devices><tpm model="tpm-crb"><backend type="external"><profile name="  "></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("name on external was marked")
	}
	if tpmsWithoutProfileName(`<domain><devices><tpm model="tpm-crb" name=""><backend type="emulator"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("name on the tpm element was marked")
	}
	if tpmsWithoutProfileName(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><encryption name=""/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("name on encryption was marked")
	}
	if tpmsWithoutProfileName(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><profile name="default-v1"><name></name></profile></backend></tpm></devices></domain>`) != nil {
		t.Fatal("nested name element was marked")
	}
	if tpmsWithoutProfileName(`<domain><devices><rng model="virtio"><backend model="random"><profile name=""></profile></backend></rng></devices></domain>`) != nil {
		t.Fatal("RNG backend was marked")
	}
	if tpmsWithoutProfileName("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if tpmsWithoutProfileName("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingTPMProfileName(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTPMProfileNames": []missingTPMProfileName{{Model: "tpm-crb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmprofilename", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明可信平台模块配置名称", "profile name", "不改设备", "data-tip", "没有写明可信平台模块版本", "tpm-crb", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"default-v1", `name=""`, "/var/lib"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a name value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmprofilename", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些模拟器可信平台模块已填写 profile name") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "配置名称已写成非空配置名，没有填写 name 的模拟器可信平台模块，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
