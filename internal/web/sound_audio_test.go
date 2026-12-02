package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundWithoutAudio(t *testing.T) {
	if !soundWithoutAudio(`<domain><devices><sound model="ich9"/></devices></domain>`) {
		t.Fatal("sound without audio was not marked")
	}
	if !soundWithoutAudio(`<domain><devices><sound model="virtio"><audio id=""/></sound></devices></domain>`) {
		t.Fatal("virtio sound with blank audio id was not marked")
	}
	if !soundWithoutAudio(`<domain><devices><sound model="ich6"><audio id="  "/></sound></devices></domain>`) {
		t.Fatal("padded blank audio id was not marked")
	}
	if !soundWithoutAudio(`<domain><devices><sound model="virtio"><audio id="1"/></sound><sound model="ich9"/></devices></domain>`) {
		t.Fatal("a second sound without audio id was not marked")
	}
	if soundWithoutAudio(`<domain><devices><sound model="ich9"><audio id="1"/></sound></devices></domain>`) {
		t.Fatal("emulated sound with audio id was marked")
	}
	if soundWithoutAudio(`<domain><devices><sound model="virtio"><audio id=" 2 "/></sound></devices></domain>`) {
		t.Fatal("padded audio id was marked")
	}
	if soundWithoutAudio(`<domain><devices></devices></domain>`) {
		t.Fatal("a guest without a sound device was marked")
	}
	if soundWithoutAudio(`<domain></domain>`) {
		t.Fatal("missing devices were marked")
	}
	if soundWithoutAudio("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if soundWithoutAudio("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersSoundAudio(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"SoundAudioBlank": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "soundaudio", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"声卡没有写明音频后端", "audio id", "不改声卡", "data-tip", "默认后端", "音频流数量", "编解码器"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "soundaudio", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "音频后端已填写") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
