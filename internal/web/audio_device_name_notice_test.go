package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutDeviceName(t *testing.T) {
	if audiosWithoutDeviceName(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutDeviceName(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio element was marked")
	}
	if audiosWithoutDeviceName(`<domain><devices><audio id="1" type="pipewire"></audio></devices></domain>`) != nil {
		t.Fatal("omitted name was marked")
	}
	if audiosWithoutDeviceName(`<domain><devices><audio id="1" type="pulseaudio"><input name="sink.input"/></audio></devices></domain>`) != nil {
		t.Fatal("filled input name was marked")
	}
	if audiosWithoutDeviceName(`<domain><devices><audio id="1" type=" PIPEWIRE "><output name=" playback "></output></audio></devices></domain>`) != nil {
		t.Fatal("typed output name was marked")
	}
	if got := audiosWithoutDeviceName(`<domain><devices><audio id="1" type="pipewire"><input name=""/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank input name: %+v", got)
	}
	if got := audiosWithoutDeviceName(`<domain><devices><audio id="2" type="pulseaudio"><output name="  "></output></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace output name: %+v", got)
	}
	if got := audiosWithoutDeviceName(`<domain><devices><audio type="pipewire"><input name=""/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("blank name without id: %+v", got)
	}
	if got := audiosWithoutDeviceName(`<domain><devices><audio id="4" type="pipewire"><input name="mic"/><output name=""/></audio><audio id="5" type="pulseaudio"><output name="  "/></audio></devices></domain>`); len(got) != 2 || got[0].ID != "4" || got[0].Side != "output" || got[1].ID != "5" || got[1].Side != "output" {
		t.Fatalf("mixed names: %+v", got)
	}
	if audiosWithoutDeviceName(`<domain><devices><audio id="1" type="alsa"><input name=""/></audio></devices></domain>`) != nil {
		t.Fatal("name on another backend was marked")
	}
	if audiosWithoutDeviceName(`<domain><devices><audio id="1" type="jack"><input name=""/></audio></devices></domain>`) != nil {
		t.Fatal("name on jack was marked")
	}
	if audiosWithoutDeviceName(`<domain><devices><audio id="1" type="pipewire" name=""><input connectPorts="system:playback_1"/></audio></devices></domain>`) != nil {
		t.Fatal("name on the audio element was marked")
	}
	if audiosWithoutDeviceName(`<domain><devices><audio id="1" type="sdl" driver="pulseaudio"><input name=""/></audio></devices></domain>`) != nil {
		t.Fatal("name on sdl was marked")
	}
	if audiosWithoutDeviceName(`<domain><devices><audio id="1" type="pulseaudio"><input><settings name=""/></input></audio></devices></domain>`) != nil {
		t.Fatal("name on settings was marked")
	}
	if audiosWithoutDeviceName("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutDeviceName("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioDeviceName(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioDeviceNames": []missingAudioDeviceName{{ID: "1", Side: "input"}, {Side: "output"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiodevicename", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备名称", "name", "不改设备", "data-tip", "没有写明音频设备连接端口", "1", "未写标识", "input", "output"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"sink.input", `name=""`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a device name via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiodevicename", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 PipeWire 或 PulseAudio 音频设备已填写 name") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "设备名称已填写，没有填写 name 的 PipeWire 或 PulseAudio 音频设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
