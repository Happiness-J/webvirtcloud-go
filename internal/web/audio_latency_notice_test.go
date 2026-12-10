package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutLatency(t *testing.T) {
	if audiosWithoutLatency(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutLatency(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio element was marked")
	}
	if audiosWithoutLatency(`<domain><devices><audio id="1" type="pipewire"></audio></devices></domain>`) != nil {
		t.Fatal("omitted latency was marked")
	}
	if audiosWithoutLatency(`<domain><devices><audio id="1" type="pulseaudio"><input latency="0"/></audio></devices></domain>`) != nil {
		t.Fatal("zero input latency was marked")
	}
	if audiosWithoutLatency(`<domain><devices><audio id="1" type=" PIPEWIRE "><output latency="20000"></output></audio></devices></domain>`) != nil {
		t.Fatal("typed output latency was marked")
	}
	if got := audiosWithoutLatency(`<domain><devices><audio id="1" type="pipewire"><input latency=""/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank input latency: %+v", got)
	}
	if got := audiosWithoutLatency(`<domain><devices><audio id="2" type="pulseaudio"><output latency="  "></output></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace output latency: %+v", got)
	}
	if got := audiosWithoutLatency(`<domain><devices><audio type="pipewire"><input latency="-1"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("negative latency without id: %+v", got)
	}
	if got := audiosWithoutLatency(`<domain><devices><audio id="3" type="pulseaudio"><output latency="1.5"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "3" || got[0].Side != "output" {
		t.Fatalf("fractional latency: %+v", got)
	}
	if got := audiosWithoutLatency(`<domain><devices><audio id="4" type="pipewire"><input latency="abc"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "4" || got[0].Side != "input" {
		t.Fatalf("text latency: %+v", got)
	}
	if got := audiosWithoutLatency(`<domain><devices><audio id="5" type="pulseaudio"><output latency=" 12 "/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "5" || got[0].Side != "output" {
		t.Fatalf("padded latency: %+v", got)
	}
	if got := audiosWithoutLatency(`<domain><devices><audio id="6" type="pipewire"><input latency="20000"/><output latency=""/></audio><audio id="7" type="pulseaudio"><output latency="no"></output></audio></devices></domain>`); len(got) != 2 || got[0].ID != "6" || got[0].Side != "output" || got[1].ID != "7" || got[1].Side != "output" {
		t.Fatalf("mixed latencies: %+v", got)
	}
	if audiosWithoutLatency(`<domain><devices><audio id="1" type="alsa"><input latency=""/></audio></devices></domain>`) != nil {
		t.Fatal("latency on another backend was marked")
	}
	if audiosWithoutLatency(`<domain><devices><audio id="1" type="jack"><input latency="-1"/></audio></devices></domain>`) != nil {
		t.Fatal("latency on jack was marked")
	}
	if audiosWithoutLatency(`<domain><devices><audio id="1" type="pipewire" latency=""><input connectPorts="system:playback_1"/></audio></devices></domain>`) != nil {
		t.Fatal("latency on the audio element was marked")
	}
	if audiosWithoutLatency(`<domain><devices><audio id="1" type="sdl" driver="pulseaudio"><input latency=""/></audio></devices></domain>`) != nil {
		t.Fatal("latency on sdl was marked")
	}
	if audiosWithoutLatency(`<domain><devices><audio id="1" type="pulseaudio"><input><settings latency=""/></input></audio></devices></domain>`) != nil {
		t.Fatal("latency on settings was marked")
	}
	if audiosWithoutLatency("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutLatency("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioLatency(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioLatencies": []missingAudioLatency{{ID: "1", Side: "input"}, {Side: "output"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiolatency", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备延迟", "latency", "不改设备", "data-tip", "没有写明音频设备连接端口", "非负整数", "1", "未写标识", "input", "output"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"20000", `latency=""`, "1.5"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a latency value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiolatency", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 PipeWire 或 PulseAudio 音频设备已填写 latency") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "延迟已写成非负整数，没有填写 latency 的 PipeWire 或 PulseAudio 音频设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
