package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutServerName(t *testing.T) {
	if audiosWithoutServerName(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutServerName(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio element was marked")
	}
	if audiosWithoutServerName(`<domain><devices><audio id="1" type="jack"></audio></devices></domain>`) != nil {
		t.Fatal("omitted serverName was marked")
	}
	if audiosWithoutServerName(`<domain><devices><audio id="1" type="jack"><input serverName="jackd"/></audio></devices></domain>`) != nil {
		t.Fatal("named input server was marked")
	}
	if audiosWithoutServerName(`<domain><devices><audio id="1" type=" PULSEAUDIO " serverName="pulse"></audio></devices></domain>`) != nil {
		t.Fatal("typed pulseaudio server was marked")
	}
	if got := audiosWithoutServerName(`<domain><devices><audio id="1" type="jack"><input serverName=""/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank input server: %+v", got)
	}
	if got := audiosWithoutServerName(`<domain><devices><audio id="2" type="jack"><output serverName="  "></output></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace output server: %+v", got)
	}
	if got := audiosWithoutServerName(`<domain><devices><audio id="3" type="pulseaudio" serverName=""></audio></devices></domain>`); len(got) != 1 || got[0].ID != "3" || got[0].Side != "audio" {
		t.Fatalf("blank pulse server: %+v", got)
	}
	if got := audiosWithoutServerName(`<domain><devices><audio type="jack"><input serverName="&#10;"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("newline server: %+v", got)
	}
	if got := audiosWithoutServerName(`<domain><devices><audio id="4" type="jack"><input serverName="jackd"/><output serverName=""/></audio><audio id="5" type="pulseaudio" serverName="  "></audio></devices></domain>`); len(got) != 2 || got[0].ID != "4" || got[0].Side != "output" || got[1].ID != "5" || got[1].Side != "audio" {
		t.Fatalf("mixed blank servers: %+v", got)
	}
	if got := audiosWithoutServerName(`<domain><devices><audio id="6" type="jack"><input serverName=""/><output serverName="jackd"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "6" || got[0].Side != "input" {
		t.Fatalf("blank and named mixed: %+v", got)
	}
	if audiosWithoutServerName(`<domain><devices><audio id="1" type="alsa"><input serverName=""/></audio></devices></domain>`) != nil {
		t.Fatal("serverName on another backend was marked")
	}
	if audiosWithoutServerName(`<domain><devices><audio id="1" type="sdl" driver="alsa"><input serverName=""/></audio></devices></domain>`) != nil {
		t.Fatal("serverName on SDL was marked")
	}
	if audiosWithoutServerName(`<domain><devices><audio id="1" type="jack" serverName=""><input/></audio></devices></domain>`) != nil {
		t.Fatal("serverName on the jack audio element was marked")
	}
	if audiosWithoutServerName(`<domain><devices><audio id="1" type="pulseaudio"><input serverName=""/></audio></devices></domain>`) != nil {
		t.Fatal("serverName on pulseaudio input was marked")
	}
	if audiosWithoutServerName(`<domain><devices><audio id="1" type="jack"><input><settings serverName=""/></input></audio></devices></domain>`) != nil {
		t.Fatal("serverName on settings was marked")
	}
	if audiosWithoutServerName("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutServerName("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioServerName(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioServerNames": []missingAudioServerName{{ID: "1", Side: "input"}, {Side: "audio"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudioservername", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备服务名", "serverName", "不改设备", "data-tip", "没有写明音频设备 SDL 驱动", "1", "未写标识", "input", "audio"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"jackd", `serverName=""`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a service name via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudioservername", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 JACK 或 PulseAudio 音频设备已填写 serverName") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "服务名已填写，没有填写 serverName 的 JACK 或 PulseAudio 音频设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
