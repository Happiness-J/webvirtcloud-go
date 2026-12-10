package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutAudioID(t *testing.T) {
	if graphicsWithoutAudioID(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutAudioID(`<domain><devices><graphics type="spice"><audio></audio></graphics></devices></domain>`) {
		t.Fatal("audio without an id attribute was marked")
	}
	if graphicsWithoutAudioID(`<domain><devices><graphics type="spice"><playback compression="on"></playback></graphics></devices></domain>`) {
		t.Fatal("graphics without an audio element was marked")
	}
	if !graphicsWithoutAudioID(`<domain><devices><graphics type="spice"><audio id=""></audio></graphics></devices></domain>`) {
		t.Fatal("blank audio id was not marked")
	}
	if !graphicsWithoutAudioID(`<domain><devices><graphics type="spice"><audio id="  "></audio></graphics></devices></domain>`) {
		t.Fatal("padded blank audio id was not marked")
	}
	for _, value := range []string{"-1", "256", "999", "1.5", "01", " 1", "1 ", "on", "off", "0x10"} {
		if !graphicsWithoutAudioID(`<domain><devices><graphics type="spice"><playback compression="on"></playback><audio id="` + value + `"></audio></graphics></devices></domain>`) {
			t.Fatalf("audio id %q was not marked", value)
		}
	}
	for _, value := range []string{"0", "1", "127", "255"} {
		if graphicsWithoutAudioID(`<domain><devices><graphics type="spice"><audio id="` + value + `"></audio></graphics></devices></domain>`) {
			t.Fatalf("audio id %q was marked", value)
		}
	}
	if !graphicsWithoutAudioID(`<domain><devices><graphics type="vnc"><audio id="0"></audio></graphics><graphics type="spice"><audio id="maybe"></audio></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid audio id was not marked")
	}
	if graphicsWithoutAudioID("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutAudioID("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsAudioID(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsAudioID": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsaudioid", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台音频编号", "audio id", "0 到 255", "不改控制台", "data-tip", "没有写明图形控制台音频压缩"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsaudioid", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "音频编号已写成 0 到 255 的整数") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
