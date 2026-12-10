package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutExactName(t *testing.T) {
	if audiosWithoutExactName(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutExactName(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio element was marked")
	}
	if audiosWithoutExactName(`<domain><devices><audio id="1" type="jack"></audio></devices></domain>`) != nil {
		t.Fatal("omitted exactName was marked")
	}
	if audiosWithoutExactName(`<domain><devices><audio id="1" type="jack"><input exactName="yes"/></audio></devices></domain>`) != nil {
		t.Fatal("yes input exact name was marked")
	}
	if audiosWithoutExactName(`<domain><devices><audio id="1" type=" JACK "><output exactName=" NO "></output></audio></devices></domain>`) != nil {
		t.Fatal("typed no exact name was marked")
	}
	if got := audiosWithoutExactName(`<domain><devices><audio id="1" type="jack"><input exactName=""/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank input exact name: %+v", got)
	}
	if got := audiosWithoutExactName(`<domain><devices><audio id="2" type="jack"><output exactName="  "></output></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace output exact name: %+v", got)
	}
	if got := audiosWithoutExactName(`<domain><devices><audio type="jack"><input exactName="maybe"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("text exact name: %+v", got)
	}
	if got := audiosWithoutExactName(`<domain><devices><audio id="4" type="jack"><input exactName="yes"/><output exactName=""/></audio><audio id="5" type="jack"><output exactName="on"/></audio></devices></domain>`); len(got) != 2 || got[0].ID != "4" || got[0].Side != "output" || got[1].ID != "5" || got[1].Side != "output" {
		t.Fatalf("mixed exact names: %+v", got)
	}
	if got := audiosWithoutExactName(`<domain><devices><audio id="6" type="jack"><input exactName="1"/><output exactName="no"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "6" || got[0].Side != "input" {
		t.Fatalf("numeric and valid mixed: %+v", got)
	}
	if audiosWithoutExactName(`<domain><devices><audio id="1" type="alsa"><input exactName=""/></audio></devices></domain>`) != nil {
		t.Fatal("exactName on another backend was marked")
	}
	if audiosWithoutExactName(`<domain><devices><audio id="1" type="jack" exactName=""><input connectPorts="system:playback_1"/></audio></devices></domain>`) != nil {
		t.Fatal("exactName on the jack audio element was marked")
	}
	if audiosWithoutExactName(`<domain><devices><audio id="1" type="pulseaudio"><input exactName="maybe"/></audio></devices></domain>`) != nil {
		t.Fatal("exactName on pulseaudio was marked")
	}
	if audiosWithoutExactName(`<domain><devices><audio id="1" type="jack"><input><settings exactName="maybe"/></input></audio></devices></domain>`) != nil {
		t.Fatal("exactName on settings was marked")
	}
	if audiosWithoutExactName("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutExactName("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioExactName(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioExactNames": []missingAudioExactName{{ID: "1", Side: "input"}, {Side: "output"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudioexactname", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备精确名称", "exactName", "不改设备", "data-tip", "没有写明音频设备连接端口", "yes", "no", "1", "未写标识", "input", "output"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"maybe", `exactName=""`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an exact name via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudioexactname", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 JACK 音频设备已填写 exactName") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "精确名称已写成 yes 或 no，没有填写 exactName 的 JACK 音频设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
