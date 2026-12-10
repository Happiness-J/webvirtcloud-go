package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutMixingEngine(t *testing.T) {
	if audiosWithoutMixingEngine(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without audio was marked")
	}
	if audiosWithoutMixingEngine(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound card audio was marked")
	}
	if audiosWithoutMixingEngine(`<domain><devices><audio id="1" type="spice"></audio></devices></domain>`) != nil {
		t.Fatal("audio without input or output was marked")
	}
	if audiosWithoutMixingEngine(`<domain><devices><audio id="1" type="pulseaudio"><input/><output mixingEngine="yes"/></audio></devices></domain>`) != nil {
		t.Fatal("omitted mixingEngine was marked")
	}
	if audiosWithoutMixingEngine(`<domain><devices><audio id="1"><input mixingEngine="yes"/><output mixingEngine="no"/></audio></devices></domain>`) != nil {
		t.Fatal("yes and no mixingEngine were marked")
	}
	if audiosWithoutMixingEngine(`<domain><devices><audio id="1"><input mixingEngine="YES"/><output mixingEngine=" No "/></audio></devices></domain>`) != nil {
		t.Fatal("case and surrounding space were marked")
	}
	if got := audiosWithoutMixingEngine(`<domain><devices><audio id="1"><input mixingEngine=""/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank input mixingEngine: %+v", got)
	}
	if got := audiosWithoutMixingEngine(`<domain><devices><audio id="2"><output mixingEngine="  "/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace output mixingEngine: %+v", got)
	}
	if got := audiosWithoutMixingEngine(`<domain><devices><audio><input mixingEngine="maybe"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("unknown mixingEngine: %+v", got)
	}
	if got := audiosWithoutMixingEngine(`<domain><devices><audio id="3"><input mixingEngine="1"/><output mixingEngine="true"/></audio></devices></domain>`); len(got) != 2 || got[0].Side != "input" || got[1].Side != "output" || got[0].ID != "3" || got[1].ID != "3" {
		t.Fatalf("both sides invalid: %+v", got)
	}
	if got := audiosWithoutMixingEngine(`<domain><devices><audio id="4" type="alsa"><input mixingEngine="yes"/><output mixingEngine="on"/></audio><audio id="8"><output mixingEngine="no"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "4" || got[0].Side != "output" {
		t.Fatalf("one invalid side among valid devices: %+v", got)
	}
	if audiosWithoutMixingEngine(`<domain><devices><audio id="1" mixingEngine="maybe"><input/></audio></devices></domain>`) != nil {
		t.Fatal("mixingEngine on the audio element was marked")
	}
	if audiosWithoutMixingEngine("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutMixingEngine("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioMixingEngine(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioMixingEngines": []missingAudioMixingEngine{{ID: "1", Side: "input"}, {Side: "output"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiomixingengine", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备混音引擎", "mixingEngine", "不改设备", "data-tip", "没有写明音频设备类型", "1", "输入", "未写标识", "输出", "yes 或 no"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pulseaudio", "maybe", `mixingEngine="on"`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a mixing engine value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiomixingengine", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些音频设备已填写") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "混音引擎已写成 yes 或 no，没有填写 mixingEngine 的输入或输出，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
