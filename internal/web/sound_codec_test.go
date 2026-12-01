package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundWithoutCodec(t *testing.T) {
	if !soundWithoutCodec(`<domain><devices><sound model="ich9"/></devices></domain>`) {
		t.Fatal("sound without codec was not marked")
	}
	if !soundWithoutCodec(`<domain><devices><sound model="virtio"><codec type=""/></sound></devices></domain>`) {
		t.Fatal("virtio sound with blank codec type was not marked")
	}
	if !soundWithoutCodec(`<domain><devices><sound model="ich6"><codec type="  "/></sound></devices></domain>`) {
		t.Fatal("padded blank codec type was not marked")
	}
	if !soundWithoutCodec(`<domain><devices><sound model="ac97"><codec/></sound></devices></domain>`) {
		t.Fatal("codec element without type was not marked")
	}
	if !soundWithoutCodec(`<domain><devices><sound model="virtio"><codec type="duplex"/></sound><sound model="ich9"/></devices></domain>`) {
		t.Fatal("a second sound without codec type was not marked")
	}
	if soundWithoutCodec(`<domain><devices><sound model="ich9"><codec type="micro"/></sound></devices></domain>`) {
		t.Fatal("emulated sound with codec type was marked")
	}
	if soundWithoutCodec(`<domain><devices><sound model="virtio"><codec type=" output "/></sound></devices></domain>`) {
		t.Fatal("padded codec type was marked")
	}
	if soundWithoutCodec(`<domain><devices></devices></domain>`) {
		t.Fatal("a guest without a sound device was marked")
	}
	if soundWithoutCodec(`<domain></domain>`) {
		t.Fatal("missing devices were marked")
	}
	if soundWithoutCodec("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if soundWithoutCodec("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersSoundCodec(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"SoundCodecBlank": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "soundcodec", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"声卡没有写明编解码器", "codec", "type", "不改声卡", "data-tip", "默认音频编解码", "多通道", "模拟型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "soundcodec", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "编解码器类型已填写") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
