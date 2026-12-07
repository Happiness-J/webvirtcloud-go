package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutType(t *testing.T) {
	if audiosWithoutType(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without audio was marked")
	}
	if !audiosWithoutType(`<domain><devices><audio id="1"></audio></devices></domain>`) {
		t.Fatal("audio without a type was not marked")
	}
	if !audiosWithoutType(`<domain><devices><audio id="1" type="other"></audio></devices></domain>`) {
		t.Fatal("unknown type was not marked")
	}
	for _, kind := range []string{"none", "pulseaudio", "spice", "pipewire", "file"} {
		if audiosWithoutType(`<domain><devices><audio id="1" type="` + kind + `"></audio></devices></domain>`) {
			t.Fatalf("%s was marked", kind)
		}
	}
	if !audiosWithoutType(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound><audio id="1"></audio></devices></domain>`) {
		t.Fatal("sound card beside an untyped audio device was not marked")
	}
	if audiosWithoutType(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) {
		t.Fatal("sound card without an audio device was marked")
	}
	if audiosWithoutType("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutType("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiotype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备类型", "type", "不改设备", "data-tip", "声卡没有写明音频后端"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiotype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有音频设备") {
		t.Fatal("empty data rendered the missing notice")
	}
}
