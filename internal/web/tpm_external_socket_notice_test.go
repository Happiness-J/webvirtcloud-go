package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTPMsWithoutExternalSocket(t *testing.T) {
	if tpmsWithoutExternalSocket(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("no tpm was marked")
	}
	if tpmsWithoutExternalSocket(`<domain><devices><tpm model="tpm-crb"><backend type="external"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("omitted source was marked")
	}
	if tpmsWithoutExternalSocket(`<domain><devices><tpm model="tpm-tis"><backend type="external"><source type="unix" mode="connect" path="/run/swtpm.sock"/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("usable socket was marked")
	}
	if tpmsWithoutExternalSocket(`<domain><devices><tpm model="tpm-crb"><backend type=" EXTERNAL "><source type=" UNIX " mode=" CONNECT " path=" /run/swtpm.sock "/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("trimmed usable socket was marked")
	}
	if got := tpmsWithoutExternalSocket(`<domain><devices><tpm model="tpm-crb"><backend type="external"><source type="tcp" mode="connect" path="/run/swtpm.sock"/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("wrong type = %+v", got)
	}
	if got := tpmsWithoutExternalSocket(`<domain><devices><tpm model="tpm-tis"><backend type="external"><source type="unix" mode="bind" path="/run/swtpm.sock"/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("wrong mode = %+v", got)
	}
	if got := tpmsWithoutExternalSocket(`<domain><devices><tpm model="tpm-crb"><backend type="external"><source type="unix" mode="connect" path=""/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("empty path = %+v", got)
	}
	if got := tpmsWithoutExternalSocket(`<domain><devices><tpm model="tpm-tis"><backend type="external"><source type="unix" mode="connect" path="   "/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("blank path = %+v", got)
	}
	if got := tpmsWithoutExternalSocket(`<domain><devices><tpm model="tpm-crb"><backend type="external"><source type="" mode="" path=""/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("blank source = %+v", got)
	}
	if got := tpmsWithoutExternalSocket(`<domain><devices><tpm><backend type="external"><source type="file" mode="client"/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "" {
		t.Fatalf("unnamed = %+v", got)
	}
	if got := tpmsWithoutExternalSocket(`<domain><devices><tpm model="tpm-crb"><backend type="external"><source type="unix" mode="connect" path="/run/ok.sock"/></backend></tpm><tpm model="tpm-tis"><backend type="external"><source type="unix" mode="listen" path="/run/bad.sock"/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("mixed = %+v", got)
	}
	if tpmsWithoutExternalSocket(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><source type="file" path="state.dat"/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("source on emulator was marked")
	}
	if tpmsWithoutExternalSocket(`<domain><devices><tpm model="tpm-crb"><backend type="passthrough"><source type="unix" mode="bind" path=""/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("source on passthrough was marked")
	}
	if got := tpmsWithoutExternalSocket(`<domain><devices><tpm model="tpm-crb"><backend type="external"><source/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("source without attributes = %+v", got)
	}
	if tpmsWithoutExternalSocket(`<domain><devices><tpm model="tpm-crb"><backend type="external"><encryption><source type="tcp" mode="bind" path=""/></encryption></backend></tpm></devices></domain>`) != nil {
		t.Fatal("nested source was marked")
	}
	if tpmsWithoutExternalSocket(`<domain><devices><rng model="virtio"><backend model="egd"><source type="unix" mode="bind" path=""/></backend></rng></devices></domain>`) != nil {
		t.Fatal("rng source was marked")
	}
	if tpmsWithoutExternalSocket("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if tpmsWithoutExternalSocket("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingTPMExternalSocket(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTPMExternalSockets": []missingTPMExternalSocket{{Model: "tpm-crb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmexternalsocket", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明可信平台模块外部套接字", "type 不是 unix", "mode 不是 connect", "path 为空", "不显示路径", "不改设备", "data-tip", "没有写明可信平台模块后端", "tpm-crb", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"/run/", ".sock"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a socket path via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmexternalsocket", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些外部可信平台模块已填写 source") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "外部套接字已写成 unix、connect 和非空路径，没有填写 source 的外部可信平台模块，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
