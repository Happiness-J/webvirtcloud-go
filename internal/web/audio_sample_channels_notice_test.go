package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutSampleChannels(t *testing.T) {
	if audiosWithoutSampleChannels(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutSampleChannels(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio id was marked")
	}
	if audiosWithoutSampleChannels(`<domain><devices><audio id="1" type="spice"><input voices="2"/></audio></devices></domain>`) != nil {
		t.Fatal("voices without settings was marked")
	}
	if audiosWithoutSampleChannels(`<domain><devices><audio id="1"><input><settings frequency="44100"/></input><output><settings channels="2"/></output></audio></devices></domain>`) != nil {
		t.Fatal("omitted channels was marked")
	}
	if audiosWithoutSampleChannels(`<domain><devices><audio id="1"><input><settings channels="2"/></input><output><settings channels="0"/></output></audio></devices></domain>`) != nil {
		t.Fatal("non-negative channels were marked")
	}
	if got := audiosWithoutSampleChannels(`<domain><devices><audio id="5"><input><settings channels=" 2 "/></input></audio></devices></domain>`); len(got) != 1 || got[0].ID != "5" || got[0].Side != "input" {
		t.Fatalf("padded channels: %+v", got)
	}
	if got := audiosWithoutSampleChannels(`<domain><devices><audio id="1"><input><settings channels=""/></input></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank input channels: %+v", got)
	}
	if got := audiosWithoutSampleChannels(`<domain><devices><audio id="2"><output><settings channels="  "/></output></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace output channels: %+v", got)
	}
	if got := audiosWithoutSampleChannels(`<domain><devices><audio><input><settings channels="stereo"/></input></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("text channels: %+v", got)
	}
	if got := audiosWithoutSampleChannels(`<domain><devices><audio id="3"><input><settings channels="-1"/></input><output><settings channels="1.5"/></output></audio></devices></domain>`); len(got) != 2 || got[0].Side != "input" || got[1].Side != "output" || got[0].ID != "3" || got[1].ID != "3" {
		t.Fatalf("negative and fractional channels: %+v", got)
	}
	if got := audiosWithoutSampleChannels(`<domain><devices><audio id="4" type="alsa"><input><settings channels="2"/></input><output><settings channels="two"/></output></audio><audio id="8"><output><settings channels="1"/></output></audio></devices></domain>`); len(got) != 1 || got[0].ID != "4" || got[0].Side != "output" {
		t.Fatalf("one invalid side among valid devices: %+v", got)
	}
	if audiosWithoutSampleChannels(`<domain><devices><audio id="1" channels="maybe"><input/></audio></devices></domain>`) != nil {
		t.Fatal("channels on the audio element was marked")
	}
	if audiosWithoutSampleChannels(`<domain><devices><audio id="1"><input channels="maybe"/></audio></devices></domain>`) != nil {
		t.Fatal("channels on the side element was marked")
	}
	if audiosWithoutSampleChannels("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutSampleChannels("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioSampleChannels(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioSampleChannels": []missingAudioSampleChannels{{ID: "1", Side: "input"}, {Side: "output"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiosamplechannels", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备采样声道", "channels", "不改设备", "data-tip", "没有写明音频设备声道数", "1", "输入", "未写标识", "输出", "非负整数"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pulseaudio", "stereo", `channels="two"`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered sample channels via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiosamplechannels", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些音频设备已填写") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "采样声道已写成非负整数，没有填写 settings channels 的输入或输出，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
