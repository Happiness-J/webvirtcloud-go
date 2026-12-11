package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTPMsWithoutPassthroughDevice(t *testing.T) {
	if tpmsWithoutPassthroughDevice(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no tpm was marked")
	}
	if tpmsWithoutPassthroughDevice(`<domain><devices><tpm model="tpm-crb"><backend type="passthrough"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("omitted device was marked")
	}
	if tpmsWithoutPassthroughDevice(`<domain><devices><tpm model="tpm-tis"><backend type="passthrough"><device path="/dev/tpm0"/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("non-empty path was marked")
	}
	if tpmsWithoutPassthroughDevice(`<domain><devices><tpm model="tpm-crb"><backend type=" PASSTHROUGH "><device path=" /dev/tpmrm0 "/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("trimmed non-empty path was marked")
	}
	if got := tpmsWithoutPassthroughDevice(`<domain><devices><tpm model="tpm-crb"><backend type="passthrough"><device path=""/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("empty path = %+v", got)
	}
	if got := tpmsWithoutPassthroughDevice(`<domain><devices><tpm model="tpm-tis"><backend type="passthrough"><device path="   "/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("blank path = %+v", got)
	}
	if got := tpmsWithoutPassthroughDevice(`<domain><devices><tpm><backend type="passthrough"><device path=""/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "" {
		t.Fatalf("unnamed = %+v", got)
	}
	if got := tpmsWithoutPassthroughDevice(`<domain><devices><tpm model="tpm-crb"><backend type="passthrough"><device path="/dev/tpm0"/></backend></tpm><tpm model="tpm-tis"><backend type="passthrough"><device path=""/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("mixed = %+v", got)
	}
	if tpmsWithoutPassthroughDevice(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><device path=""/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("device on emulator was marked")
	}
	if tpmsWithoutPassthroughDevice(`<domain><devices><tpm model="tpm-crb"><backend type="external"><device path=""/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("device on external was marked")
	}
	if tpmsWithoutPassthroughDevice(`<domain><devices><tpm model="tpm-crb"><backend type="passthrough"><device/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("device without path was marked")
	}
	if tpmsWithoutPassthroughDevice(`<domain><devices><tpm model="tpm-crb" path=""><backend type="passthrough"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("tpm path was marked")
	}
	if tpmsWithoutPassthroughDevice(`<domain><devices><tpm model="tpm-crb"><backend type="passthrough"><encryption><device path=""/></encryption></backend></tpm></devices></domain>`) != nil {
		t.Fatal("nested device was marked")
	}
	if tpmsWithoutPassthroughDevice(`<domain><devices><rng model="virtio"><backend model="random"><device path=""/></backend></rng></devices></domain>`) != nil {
		t.Fatal("rng device was marked")
	}
	if tpmsWithoutPassthroughDevice("<not") != nil {
		t.Fatal("broken xml was marked")
	}
	if tpmsWithoutPassthroughDevice("  ") != nil {
		t.Fatal("blank xml was marked")
	}
}

func TestVMDetailRendersMissingTPMPassthroughDevice(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTPMPassthroughDevices": []missingTPMPassthroughDevice{{Model: "tpm-crb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmdevpath", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明可信平台模块直通设备", "device path", "不显示路径", "不改设备", "data-tip", "没有写明可信平台模块后端", "tpm-crb", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"/dev/tpm", "tpm0"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a device path via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmdevpath", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些直通可信平台模块已填写 device path") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "直通设备路径已写成非空路径，没有填写 path 的直通可信平台模块，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
