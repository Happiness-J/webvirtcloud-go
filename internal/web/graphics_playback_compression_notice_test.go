package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestGraphicsWithoutPlaybackCompression(t *testing.T) {
	if graphicsWithoutPlaybackCompression(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without graphics was marked")
	}
	if graphicsWithoutPlaybackCompression(`<domain><devices><graphics type="spice"><zlib compression="auto"></zlib></graphics></devices></domain>`) {
		t.Fatal("graphics without a playback element was marked")
	}
	if graphicsWithoutPlaybackCompression(`<domain><devices><graphics type="spice" compression="on"></graphics></devices></domain>`) {
		t.Fatal("graphics without a playback element was marked")
	}
	if !graphicsWithoutPlaybackCompression(`<domain><devices><graphics type="spice"><playback></playback></graphics></devices></domain>`) {
		t.Fatal("playback without compression was not marked")
	}
	if !graphicsWithoutPlaybackCompression(`<domain><devices><graphics type="spice"><playback compression=""></playback></graphics></devices></domain>`) {
		t.Fatal("blank playback compression was not marked")
	}
	if !graphicsWithoutPlaybackCompression(`<domain><devices><graphics type="spice"><playback compression="  "></playback></graphics></devices></domain>`) {
		t.Fatal("padded blank playback compression was not marked")
	}
	for _, value := range []string{"maybe", "auto", "never", "always", "yes", "no"} {
		if !graphicsWithoutPlaybackCompression(`<domain><devices><graphics type="spice"><zlib compression="always"></zlib><playback compression="` + value + `"></playback></graphics></devices></domain>`) {
			t.Fatalf("playback compression %q was not marked", value)
		}
	}
	for _, value := range []string{"on", "off", " On ", "OFF"} {
		if graphicsWithoutPlaybackCompression(`<domain><devices><graphics type="spice"><playback compression="` + value + `"></playback></graphics></devices></domain>`) {
			t.Fatalf("known playback compression %q was marked", value)
		}
	}
	if !graphicsWithoutPlaybackCompression(`<domain><devices><graphics type="vnc"><playback compression="on"></playback></graphics><graphics type="spice"><playback compression="maybe"></playback></graphics></devices></domain>`) {
		t.Fatal("a second console with an invalid playback compression was not marked")
	}
	if graphicsWithoutPlaybackCompression("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if graphicsWithoutPlaybackCompression("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingGraphicsPlaybackCompression(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingGraphicsPlaybackCompression": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsplaybackcompression", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明图形控制台音频压缩", "playback", "on", "off", "不改控制台", "data-tip", "没有写明图形控制台无损压缩"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missinggraphicsplaybackcompression", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "音频压缩已写成 on 或 off") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
