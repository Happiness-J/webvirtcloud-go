package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestTPMsWithoutStateSource(t *testing.T) {
	if tpmsWithoutStateSource(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a TPM was marked")
	}
	if tpmsWithoutStateSource(`<domain><devices><tpm model="tpm-crb"><backend type="emulator" version="2.0"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("omitted source was marked")
	}
	if tpmsWithoutStateSource(`<domain><devices><tpm model="tpm-tis"><backend type="emulator"><source type="file" path="/var/lib/swtpm/state.dat"/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("absolute file source was marked")
	}
	if tpmsWithoutStateSource(`<domain><devices><tpm model="tpm-crb"><backend type=" EMULATOR "><source type=" DIR " path="/var/lib/swtpm/state"/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("padded dir source was marked")
	}
	if got := tpmsWithoutStateSource(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><source type="file" path="state.dat"/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("relative file: %+v", got)
	}
	if got := tpmsWithoutStateSource(`<domain><devices><tpm model="tpm-tis"><backend type="emulator"><source type="dir" path="state"/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("relative dir: %+v", got)
	}
	if got := tpmsWithoutStateSource(`<domain><devices><tpm model="tpm-spapr"><backend type="emulator"><source type="file" path=" /var/lib/swtpm/state.dat"/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-spapr" {
		t.Fatalf("padded path: %+v", got)
	}
	if got := tpmsWithoutStateSource(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><source type="file" path="/var/lib/swtpm/state.dat&#10;extra"/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("newline path: %+v", got)
	}
	if got := tpmsWithoutStateSource(`<domain><devices><tpm><backend type="emulator"><source type="socket" path="/var/run/swtpm.sock"/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "" {
		t.Fatalf("socket type without model: %+v", got)
	}
	if got := tpmsWithoutStateSource(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><source type="" path="/var/lib/swtpm/state.dat"/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("blank type: %+v", got)
	}
	if got := tpmsWithoutStateSource(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><source type="file" path=""/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("blank path: %+v", got)
	}
	if got := tpmsWithoutStateSource(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><source type="dir"/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-crb" {
		t.Fatalf("omitted path attribute: %+v", got)
	}
	if got := tpmsWithoutStateSource(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><source type="file" path="/var/lib/swtpm/state.dat"/></backend></tpm><tpm model="tpm-tis"><backend type="emulator"><source type="file" path="state.dat"/></backend></tpm></devices></domain>`); len(got) != 1 || got[0].Model != "tpm-tis" {
		t.Fatalf("mixed sources: %+v", got)
	}
	if tpmsWithoutStateSource(`<domain><devices><tpm model="tpm-crb"><backend type="passthrough"><source type="file" path="state.dat"/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("source on passthrough was marked")
	}
	if tpmsWithoutStateSource(`<domain><devices><tpm model="tpm-crb"><backend type="external"><source type="unix" mode="connect" path=""/></backend></tpm></devices></domain>`) != nil {
		t.Fatal("source on external was marked")
	}
	if tpmsWithoutStateSource(`<domain><devices><tpm model="tpm-crb" source=""><backend type="emulator"></backend></tpm></devices></domain>`) != nil {
		t.Fatal("attribute on the tpm element was marked")
	}
	if tpmsWithoutStateSource(`<domain><devices><tpm model="tpm-crb"><backend type="emulator"><encryption><source type="file" path="state.dat"/></encryption></backend></tpm></devices></domain>`) != nil {
		t.Fatal("source nested under encryption was marked")
	}
	if tpmsWithoutStateSource(`<domain><devices><rng model="virtio"><backend model="random"><source type="file" path="state.dat"/></backend></rng></devices></domain>`) != nil {
		t.Fatal("RNG source was marked")
	}
	if tpmsWithoutStateSource("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if tpmsWithoutStateSource("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingTPMStateSource(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTPMStateSources": []missingTPMStateSource{{Model: "tpm-crb"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmstatesource", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明可信平台模块状态来源", "source", "file", "dir", "不显示路径", "不改设备", "data-tip", "没有写明可信平台模块版本", "tpm-crb", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"/var/lib", "state.dat"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a source path via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtpmstatesource", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些模拟器可信平台模块已填写 source") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "状态来源已写成 file 加绝对文件或 dir 加绝对目录，没有填写 source 的模拟器可信平台模块，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}

func TestCommandSearchClearsWithSearchEvent(t *testing.T) {
	raw, err := staticFS.ReadFile("static/command.js")
	if err != nil {
		t.Fatal(err)
	}
	body := string(raw)
	if !strings.Contains(body, "elements.search.addEventListener('search', filterItems);") {
		t.Fatal("clearing the search box does not recount the catalog")
	}
	if !strings.Contains(body, "elements.search.addEventListener('input', filterItems);") {
		t.Fatal("typing in the search box no longer filters")
	}
}
