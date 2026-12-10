package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutVoices(t *testing.T) {
	if audiosWithoutVoices(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutVoices(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio id was marked")
	}
	if audiosWithoutVoices(`<domain><devices><audio id="1" type="spice"></audio></devices></domain>`) != nil {
		t.Fatal("audio type without voices was marked")
	}
	if audiosWithoutVoices(`<domain><devices><audio id="1" type="pulseaudio"><input/><output voices="2"/></audio></devices></domain>`) != nil {
		t.Fatal("omitted voices was marked")
	}
	if audiosWithoutVoices(`<domain><devices><audio id="1"><input voices="1"/><output voices="0"/></audio></devices></domain>`) != nil {
		t.Fatal("non-negative voices were marked")
	}
	if got := audiosWithoutVoices(`<domain><devices><audio id="5"><input voices=" 2 "/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "5" || got[0].Side != "input" {
		t.Fatalf("padded voices: %+v", got)
	}
	if got := audiosWithoutVoices(`<domain><devices><audio id="1"><input voices=""/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank input voices: %+v", got)
	}
	if got := audiosWithoutVoices(`<domain><devices><audio id="2"><output voices="  "/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace output voices: %+v", got)
	}
	if got := audiosWithoutVoices(`<domain><devices><audio><input voices="many"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("text voices: %+v", got)
	}
	if got := audiosWithoutVoices(`<domain><devices><audio id="3"><input voices="-1"/><output voices="1.5"/></audio></devices></domain>`); len(got) != 2 || got[0].Side != "input" || got[1].Side != "output" || got[0].ID != "3" || got[1].ID != "3" {
		t.Fatalf("negative and fractional voices: %+v", got)
	}
	if got := audiosWithoutVoices(`<domain><devices><audio id="4" type="alsa"><input voices="2"/><output voices="two"/></audio><audio id="8"><output voices="4"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "4" || got[0].Side != "output" {
		t.Fatalf("one invalid side among valid devices: %+v", got)
	}
	if audiosWithoutVoices(`<domain><devices><audio id="1" voices="maybe"><input/></audio></devices></domain>`) != nil {
		t.Fatal("voices on the audio element was marked")
	}
	if audiosWithoutVoices("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutVoices("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioVoices(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioVoices": []missingAudioVoices{{ID: "1", Side: "input"}, {Side: "output"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiovoices", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备声道数", "voices", "不改设备", "data-tip", "没有写明音频设备类型", "1", "输入", "未写标识", "输出", "非负整数"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pulseaudio", "many", `voices="two"`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a voice value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiovoices", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些音频设备已填写") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "声道数已写成非负整数，没有填写 voices 的输入或输出，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
