package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutSDLDriver(t *testing.T) {
	if audiosWithoutSDLDriver(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutSDLDriver(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio element was marked")
	}
	if audiosWithoutSDLDriver(`<domain><devices><audio id="1" type="sdl"></audio></devices></domain>`) != nil {
		t.Fatal("omitted driver was marked")
	}
	if audiosWithoutSDLDriver(`<domain><devices><audio id="1" type="sdl" driver="alsa"></audio></devices></domain>`) != nil {
		t.Fatal("alsa driver was marked")
	}
	if audiosWithoutSDLDriver(`<domain><devices><audio id="1" type=" SDL " driver="PulseAudio"></audio></devices></domain>`) != nil {
		t.Fatal("typed SDL pulseaudio driver was marked")
	}
	for _, driver := range []string{"esd", "alsa", "arts", "pulseaudio", "ESD", "ARTS"} {
		if audiosWithoutSDLDriver(`<domain><devices><audio id="1" type="sdl" driver="`+driver+`"></audio></devices></domain>`) != nil {
			t.Fatalf("known driver %s was marked", driver)
		}
	}
	if got := audiosWithoutSDLDriver(`<domain><devices><audio id="1" type="sdl" driver=""></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("blank driver: %+v", got)
	}
	if got := audiosWithoutSDLDriver(`<domain><devices><audio id="2" type="sdl" driver="  "></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" {
		t.Fatalf("whitespace driver: %+v", got)
	}
	if got := audiosWithoutSDLDriver(`<domain><devices><audio id="3" type="sdl" driver=" alsa"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "3" {
		t.Fatalf("padded driver: %+v", got)
	}
	if got := audiosWithoutSDLDriver(`<domain><devices><audio type="sdl" driver="oss"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" {
		t.Fatalf("unknown driver: %+v", got)
	}
	if got := audiosWithoutSDLDriver(`<domain><devices><audio id="4" type="sdl" driver="coreaudio"></audio><audio id="5" type="sdl" driver="pulseaudio&#10;extra"></audio></devices></domain>`); len(got) != 2 || got[0].ID != "4" || got[1].ID != "5" {
		t.Fatalf("unknown and broken driver: %+v", got)
	}
	if got := audiosWithoutSDLDriver(`<domain><devices><audio id="6" type="sdl" driver="yes"></audio><audio id="8" type="sdl" driver="esd"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "6" {
		t.Fatalf("text and known mixed: %+v", got)
	}
	if audiosWithoutSDLDriver(`<domain><devices><audio id="1" type="pulseaudio" driver="maybe"></audio></devices></domain>`) != nil {
		t.Fatal("driver on another backend was marked")
	}
	if audiosWithoutSDLDriver(`<domain><devices><audio id="1" type="sdl"><input driver="maybe"/></audio></devices></domain>`) != nil {
		t.Fatal("driver on input was marked")
	}
	if audiosWithoutSDLDriver(`<domain><devices><audio id="1" type="sdl"><output><settings driver="maybe"/></output></audio></devices></domain>`) != nil {
		t.Fatal("driver on settings was marked")
	}
	if audiosWithoutSDLDriver("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutSDLDriver("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioSDLDriver(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioSDLDrivers": []missingAudioSDLDriver{{ID: "1"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiosdldriver", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备 SDL 驱动", "driver", "不改设备", "data-tip", "没有写明音频设备类型", "1", "未写标识", "esd", "alsa", "arts", "pulseaudio"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pipewire", "maybe", `driver="yes"`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an SDL driver via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiosdldriver", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 SDL 音频设备已填写 driver") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "SDL 驱动已写成 esd、alsa、arts 或 pulseaudio，没有填写 driver 的 SDL 音频设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
