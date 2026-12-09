package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundsWithoutCodecType(t *testing.T) {
	if soundsWithoutCodecType(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without sound was marked")
	}
	if soundsWithoutCodecType(`<domain><devices><sound model="ich9"></sound></devices></domain>`) {
		t.Fatal("sound without a codec element was marked")
	}
	if !soundsWithoutCodecType(`<domain><devices><sound model="virtio"><codec></codec></sound></devices></domain>`) {
		t.Fatal("codec without type was not marked")
	}
	if !soundsWithoutCodecType(`<domain><devices><sound model="ich6"><codec type=""></codec></sound></devices></domain>`) {
		t.Fatal("blank codec type was not marked")
	}
	if !soundsWithoutCodecType(`<domain><devices><sound model="ac97"><codec type="  "></codec></sound></devices></domain>`) {
		t.Fatal("padded blank codec type was not marked")
	}
	if !soundsWithoutCodecType(`<domain><devices><sound model="virtio"><codec type="other"></codec></sound></devices></domain>`) {
		t.Fatal("unknown codec type was not marked")
	}
	for _, kind := range []string{"duplex", "micro", "output", " Duplex ", "MICRO"} {
		if soundsWithoutCodecType(`<domain><devices><sound model="ich9"><codec type="` + kind + `"></codec></sound></devices></domain>`) {
			t.Fatalf("known codec type %q was marked", kind)
		}
	}
	if !soundsWithoutCodecType(`<domain><devices><sound model="virtio"><codec type="duplex"></codec></sound><sound model="ich9"><codec type="alsa"></codec></sound></devices></domain>`) {
		t.Fatal("a second sound with an unknown codec type was not marked")
	}
	if soundsWithoutCodecType("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if soundsWithoutCodecType("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingSoundCodecType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSoundCodecType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundcodectype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明声卡编解码器类型", "duplex", "micro", "output", "不改声卡", "data-tip", "没有写明声卡型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundcodectype", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "编解码器类型已是 duplex") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
