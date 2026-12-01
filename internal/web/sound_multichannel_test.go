package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundWithoutMultichannel(t *testing.T) {
	if !soundWithoutMultichannel(`<domain><devices><sound model="ich9"/></devices></domain>`) {
		t.Fatal("sound without multichannel was not marked")
	}
	if !soundWithoutMultichannel(`<domain><devices><sound model="virtio" multichannel=""/></devices></domain>`) {
		t.Fatal("virtio sound with blank multichannel was not marked")
	}
	if !soundWithoutMultichannel(`<domain><devices><sound model="ich6" multichannel="  "/></devices></domain>`) {
		t.Fatal("padded blank multichannel was not marked")
	}
	if !soundWithoutMultichannel(`<domain><devices><sound model="ac97" multichannel="no"/></devices></domain>`) {
		t.Fatal("sound with multichannel no was not marked")
	}
	if !soundWithoutMultichannel(`<domain><devices><sound model="ich9" multichannel="maybe"/></devices></domain>`) {
		t.Fatal("sound with other multichannel was not marked")
	}
	if !soundWithoutMultichannel(`<domain><devices><sound model="virtio" multichannel="yes"/><sound model="ich9"/></devices></domain>`) {
		t.Fatal("a second sound without multichannel was not marked")
	}
	if soundWithoutMultichannel(`<domain><devices><sound model="ich9" multichannel="yes"/></devices></domain>`) {
		t.Fatal("emulated sound with multichannel yes was marked")
	}
	if soundWithoutMultichannel(`<domain><devices><sound model="virtio" multichannel=" YES "/></devices></domain>`) {
		t.Fatal("padded multichannel yes was marked")
	}
	if soundWithoutMultichannel(`<domain><devices></devices></domain>`) {
		t.Fatal("a guest without a sound device was marked")
	}
	if soundWithoutMultichannel(`<domain></domain>`) {
		t.Fatal("missing devices were marked")
	}
	if soundWithoutMultichannel("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if soundWithoutMultichannel("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersSoundMultichannel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"SoundMultichannelOff": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "soundmultichannel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"声卡没有打开多通道", "multichannel", "yes", "不改声卡", "data-tip", "单声道", "模拟型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "soundmultichannel", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "多通道已写成 yes") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
