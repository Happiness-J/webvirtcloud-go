package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundWithoutStreams(t *testing.T) {
	if !soundWithoutStreams(`<domain><devices><sound model="ich9"/></devices></domain>`) {
		t.Fatal("sound without streams was not marked")
	}
	if !soundWithoutStreams(`<domain><devices><sound model="virtio" streams=""/></devices></domain>`) {
		t.Fatal("virtio sound with blank streams was not marked")
	}
	if !soundWithoutStreams(`<domain><devices><sound model="ich6" streams="  "/></devices></domain>`) {
		t.Fatal("padded blank streams was not marked")
	}
	if !soundWithoutStreams(`<domain><devices><sound model="virtio" streams="2"/><sound model="ich9"/></devices></domain>`) {
		t.Fatal("a second sound without streams was not marked")
	}
	if soundWithoutStreams(`<domain><devices><sound model="ich9" streams="1"/></devices></domain>`) {
		t.Fatal("emulated sound with streams was marked")
	}
	if soundWithoutStreams(`<domain><devices><sound model="virtio" streams=" 2 "/></devices></domain>`) {
		t.Fatal("padded streams value was marked")
	}
	if soundWithoutStreams(`<domain><devices></devices></domain>`) {
		t.Fatal("a guest without a sound device was marked")
	}
	if soundWithoutStreams(`<domain></domain>`) {
		t.Fatal("missing devices were marked")
	}
	if soundWithoutStreams("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if soundWithoutStreams("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersSoundStreams(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"SoundStreamsBlank": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "soundstreams", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"声卡没有写明音频流数量", "streams", "不改声卡", "data-tip", "默认流数", "多通道", "编解码器", "模拟型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "soundstreams", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "音频流数量已填写") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
