package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutSampleFrequency(t *testing.T) {
	if audiosWithoutSampleFrequency(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutSampleFrequency(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio id was marked")
	}
	if audiosWithoutSampleFrequency(`<domain><devices><audio id="1" type="spice"><input bufferLength="512"/></audio></devices></domain>`) != nil {
		t.Fatal("buffer length without settings was marked")
	}
	if audiosWithoutSampleFrequency(`<domain><devices><audio id="1"><input><settings channels="2"/></input><output><settings frequency="44100"/></output></audio></devices></domain>`) != nil {
		t.Fatal("omitted frequency was marked")
	}
	if audiosWithoutSampleFrequency(`<domain><devices><audio id="1"><input><settings frequency="44100"/></input><output><settings frequency="0"/></output></audio></devices></domain>`) != nil {
		t.Fatal("non-negative frequencies were marked")
	}
	if got := audiosWithoutSampleFrequency(`<domain><devices><audio id="5"><input><settings frequency=" 48000 "/></input></audio></devices></domain>`); len(got) != 1 || got[0].ID != "5" || got[0].Side != "input" {
		t.Fatalf("padded frequency: %+v", got)
	}
	if got := audiosWithoutSampleFrequency(`<domain><devices><audio id="1"><input><settings frequency=""/></input></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank input frequency: %+v", got)
	}
	if got := audiosWithoutSampleFrequency(`<domain><devices><audio id="2"><output><settings frequency="  "/></output></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace output frequency: %+v", got)
	}
	if got := audiosWithoutSampleFrequency(`<domain><devices><audio><input><settings frequency="high"/></input></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("text frequency: %+v", got)
	}
	if got := audiosWithoutSampleFrequency(`<domain><devices><audio id="3"><input><settings frequency="-1"/></input><output><settings frequency="1.5"/></output></audio></devices></domain>`); len(got) != 2 || got[0].Side != "input" || got[1].Side != "output" || got[0].ID != "3" || got[1].ID != "3" {
		t.Fatalf("negative and fractional frequency: %+v", got)
	}
	if got := audiosWithoutSampleFrequency(`<domain><devices><audio id="4" type="alsa"><input><settings frequency="44100"/></input><output><settings frequency="two"/></output></audio><audio id="8"><output><settings frequency="48000"/></output></audio></devices></domain>`); len(got) != 1 || got[0].ID != "4" || got[0].Side != "output" {
		t.Fatalf("one invalid side among valid devices: %+v", got)
	}
	if audiosWithoutSampleFrequency(`<domain><devices><audio id="1" frequency="maybe"><input/></audio></devices></domain>`) != nil {
		t.Fatal("frequency on the audio element was marked")
	}
	if audiosWithoutSampleFrequency(`<domain><devices><audio id="1"><input frequency="maybe"/></audio></devices></domain>`) != nil {
		t.Fatal("frequency on the side element was marked")
	}
	if audiosWithoutSampleFrequency("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutSampleFrequency("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioSampleFrequency(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioSampleFrequencies": []missingAudioSampleFrequency{{ID: "1", Side: "input"}, {Side: "output"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiosamplefrequency", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备采样频率", "frequency", "不改设备", "data-tip", "没有写明音频设备缓冲长度", "1", "输入", "未写标识", "输出", "非负整数"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pulseaudio", "high", `frequency="two"`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a sample frequency via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiosamplefrequency", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些音频设备已填写") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "采样频率已写成非负整数，没有填写 settings frequency 的输入或输出，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
