package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutStreamName(t *testing.T) {
	if audiosWithoutStreamName(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutStreamName(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio element was marked")
	}
	if audiosWithoutStreamName(`<domain><devices><audio id="1" type="pipewire"></audio></devices></domain>`) != nil {
		t.Fatal("omitted streamName was marked")
	}
	if audiosWithoutStreamName(`<domain><devices><audio id="1" type="pulseaudio"><input streamName="sink.input"/></audio></devices></domain>`) != nil {
		t.Fatal("filled input stream name was marked")
	}
	if audiosWithoutStreamName(`<domain><devices><audio id="1" type=" PIPEWIRE "><output streamName=" playback "></output></audio></devices></domain>`) != nil {
		t.Fatal("typed output stream name was marked")
	}
	if got := audiosWithoutStreamName(`<domain><devices><audio id="1" type="pipewire"><input streamName=""/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank input stream name: %+v", got)
	}
	if got := audiosWithoutStreamName(`<domain><devices><audio id="2" type="pulseaudio"><output streamName="  "></output></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace output stream name: %+v", got)
	}
	if got := audiosWithoutStreamName(`<domain><devices><audio type="pipewire"><input streamName=""/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("blank stream name without id: %+v", got)
	}
	if got := audiosWithoutStreamName(`<domain><devices><audio id="4" type="pipewire"><input streamName="mic"/><output streamName=""/></audio><audio id="5" type="pulseaudio"><output streamName="  "/></audio></devices></domain>`); len(got) != 2 || got[0].ID != "4" || got[0].Side != "output" || got[1].ID != "5" || got[1].Side != "output" {
		t.Fatalf("mixed stream names: %+v", got)
	}
	if audiosWithoutStreamName(`<domain><devices><audio id="1" type="alsa"><input streamName=""/></audio></devices></domain>`) != nil {
		t.Fatal("streamName on another backend was marked")
	}
	if audiosWithoutStreamName(`<domain><devices><audio id="1" type="jack"><input streamName=""/></audio></devices></domain>`) != nil {
		t.Fatal("streamName on jack was marked")
	}
	if audiosWithoutStreamName(`<domain><devices><audio id="1" type="pipewire" streamName=""><input connectPorts="system:playback_1"/></audio></devices></domain>`) != nil {
		t.Fatal("streamName on the audio element was marked")
	}
	if audiosWithoutStreamName(`<domain><devices><audio id="1" type="sdl" driver="pulseaudio"><input streamName=""/></audio></devices></domain>`) != nil {
		t.Fatal("streamName on sdl was marked")
	}
	if audiosWithoutStreamName(`<domain><devices><audio id="1" type="pulseaudio"><input><settings streamName=""/></input></audio></devices></domain>`) != nil {
		t.Fatal("streamName on settings was marked")
	}
	if audiosWithoutStreamName("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutStreamName("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioStreamName(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioStreamNames": []missingAudioStreamName{{ID: "1", Side: "input"}, {Side: "output"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiostreamname", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备流名称", "streamName", "不改设备", "data-tip", "没有写明音频设备连接端口", "1", "未写标识", "input", "output"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"sink.input", `streamName=""`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a stream name via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiostreamname", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 PipeWire 或 PulseAudio 音频设备已填写 streamName") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "流名称已填写，没有填写 streamName 的 PipeWire 或 PulseAudio 音频设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
