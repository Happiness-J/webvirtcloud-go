package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundsWithoutModel(t *testing.T) {
	if soundsWithoutModel(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without sound was marked")
	}
	if !soundsWithoutModel(`<domain><devices><sound multichannel="yes"><codec type="micro"></codec></sound></devices></domain>`) {
		t.Fatal("sound without a model was not marked")
	}
	if !soundsWithoutModel(`<domain><devices><sound model="other"></sound></devices></domain>`) {
		t.Fatal("unknown model was not marked")
	}
	for _, model := range []string{"virtio", "ich9", "ac97", "usb"} {
		if soundsWithoutModel(`<domain><devices><sound model="` + model + `" multichannel="yes"></sound></devices></domain>`) {
			t.Fatalf("%s was marked", model)
		}
	}
	if soundsWithoutModel("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if soundsWithoutModel("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingSoundModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSoundModel": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundmodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明声卡型号", "model", "virtio", "不改声卡", "data-tip", "声卡仍是模拟型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundmodel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有声卡") {
		t.Fatal("empty data rendered the missing notice")
	}
}
