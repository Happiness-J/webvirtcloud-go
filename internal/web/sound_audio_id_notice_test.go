package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundsWithoutAudioID(t *testing.T) {
	if soundsWithoutAudioID(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without sound was marked")
	}
	if soundsWithoutAudioID(`<domain><devices><sound model="ich9"></sound></devices></domain>`) {
		t.Fatal("sound without audio was marked")
	}
	if !soundsWithoutAudioID(`<domain><devices><sound model="virtio"><audio id=""></audio></sound></devices></domain>`) {
		t.Fatal("blank audio id was not marked")
	}
	if !soundsWithoutAudioID(`<domain><devices><sound model="ich6"><audio id="  "></audio></sound></devices></domain>`) {
		t.Fatal("padded blank audio id was not marked")
	}
	if !soundsWithoutAudioID(`<domain><devices><sound model="ich9"><audio></audio></sound></devices></domain>`) {
		t.Fatal("audio without an id was not marked")
	}
	if soundsWithoutAudioID(`<domain><devices><sound model="virtio"><audio id="1"></audio></sound></devices></domain>`) {
		t.Fatal("filled audio id was marked")
	}
	if soundsWithoutAudioID(`<domain><devices><sound model="ich9"><audio id=" 2 "></audio></sound></devices></domain>`) {
		t.Fatal("padded audio id was marked")
	}
	if !soundsWithoutAudioID(`<domain><devices><sound model="virtio"><audio id="1"></audio></sound><sound model="ich9"><audio id=""></audio></sound></devices></domain>`) {
		t.Fatal("a second sound with a blank audio id was not marked")
	}
	if soundsWithoutAudioID("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if soundsWithoutAudioID("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingSoundAudio(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSoundAudio": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundaudio", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明声卡音频后端", "audio", "id", "不改声卡", "data-tip", "声卡没有写明音频后端"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundaudio", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "音频后端标识已填写") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
