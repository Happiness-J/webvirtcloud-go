package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutTimerPeriod(t *testing.T) {
	if audiosWithoutTimerPeriod(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without audio was marked")
	}
	if audiosWithoutTimerPeriod(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound card audio was marked")
	}
	if audiosWithoutTimerPeriod(`<domain><devices><audio id="1" type="spice"></audio></devices></domain>`) != nil {
		t.Fatal("audio without timerPeriod was marked")
	}
	if got := audiosWithoutTimerPeriod(`<domain><devices><audio id="1" timerPeriod=""></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("blank timerPeriod: %+v", got)
	}
	if got := audiosWithoutTimerPeriod(`<domain><devices><audio id="2" timerPeriod="  "></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" {
		t.Fatalf("whitespace timerPeriod: %+v", got)
	}
	if got := audiosWithoutTimerPeriod(`<domain><devices><audio timerPeriod="-1"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" {
		t.Fatalf("negative timerPeriod: %+v", got)
	}
	if got := audiosWithoutTimerPeriod(`<domain><devices><audio id="3" timerPeriod="1.5"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "3" {
		t.Fatalf("fractional timerPeriod: %+v", got)
	}
	if got := audiosWithoutTimerPeriod(`<domain><devices><audio id="4" timerPeriod="abc"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "4" {
		t.Fatalf("text timerPeriod: %+v", got)
	}
	if got := audiosWithoutTimerPeriod(`<domain><devices><audio id="5" timerPeriod=" 12 "></audio></devices></domain>`); len(got) != 1 || got[0].ID != "5" {
		t.Fatalf("padded timerPeriod: %+v", got)
	}
	if audiosWithoutTimerPeriod(`<domain><devices><audio id="1" timerPeriod="0"></audio></devices></domain>`) != nil {
		t.Fatal("zero timerPeriod was marked")
	}
	if audiosWithoutTimerPeriod(`<domain><devices><audio id="1" type="pulseaudio" timerPeriod="100"></audio></devices></domain>`) != nil {
		t.Fatal("positive timerPeriod was marked")
	}
	if got := audiosWithoutTimerPeriod(`<domain><devices><audio id="1" timerPeriod="50"></audio><audio id="8" timerPeriod=""></audio></devices></domain>`); len(got) != 1 || got[0].ID != "8" {
		t.Fatalf("one blank timerPeriod among valid devices: %+v", got)
	}
	if audiosWithoutTimerPeriod("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutTimerPeriod("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioTimerPeriod(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioTimerPeriods": []missingAudioTimerPeriod{{ID: "1"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiotimerperiod", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备定时周期", "timerPeriod", "不改设备", "data-tip", "没有写明音频设备标识", "1", "未写标识", "非负整数"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"100", "pulseaudio", "1.5"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an audio timer period value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiotimerperiod", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些音频设备已填写") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "定时周期已写成非负整数，没有填写 timerPeriod 的音频设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
