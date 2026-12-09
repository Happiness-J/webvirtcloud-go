package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutID(t *testing.T) {
	if audiosWithoutID(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without an audio device was marked")
	}
	if !audiosWithoutID(`<domain><devices><audio type="spice"></audio></devices></domain>`) {
		t.Fatal("audio without an id was not marked")
	}
	if !audiosWithoutID(`<domain><devices><audio type="pulseaudio" id=""></audio></devices></domain>`) {
		t.Fatal("empty id was not marked")
	}
	if !audiosWithoutID(`<domain><devices><audio type="alsa" id="  "></audio></devices></domain>`) {
		t.Fatal("blank id was not marked")
	}
	if audiosWithoutID(`<domain><devices><audio type="spice" id="1"></audio></devices></domain>`) {
		t.Fatal("filled id was marked")
	}
	if !audiosWithoutID(`<domain><devices><audio type="spice" id="1"></audio><audio type="pulseaudio"></audio></devices></domain>`) {
		t.Fatal("one missing id among filled ids was not marked")
	}
	if audiosWithoutID(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) {
		t.Fatal("sound-card audio reference was marked as an audio device")
	}
	if audiosWithoutID("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutID("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioID(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioID": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudioid", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备标识", "id", "不改设备", "data-tip", "没有写明音频设备类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudioid", quiet); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有音频设备，但没有填写 id") {
		t.Fatal("empty data rendered the missing notice")
	}
}
