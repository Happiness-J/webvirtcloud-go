package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutFixedSettings(t *testing.T) {
	if audiosWithoutFixedSettings(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without audio was marked")
	}
	if audiosWithoutFixedSettings(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound card audio was marked")
	}
	if audiosWithoutFixedSettings(`<domain><devices><audio id="1" type="spice"></audio></devices></domain>`) != nil {
		t.Fatal("audio without input or output was marked")
	}
	if audiosWithoutFixedSettings(`<domain><devices><audio id="1" type="pulseaudio"><input/><output fixedSettings="yes"/></audio></devices></domain>`) != nil {
		t.Fatal("omitted fixedSettings was marked")
	}
	if audiosWithoutFixedSettings(`<domain><devices><audio id="1"><input fixedSettings="yes"/><output fixedSettings="no"/></audio></devices></domain>`) != nil {
		t.Fatal("yes and no fixedSettings were marked")
	}
	if audiosWithoutFixedSettings(`<domain><devices><audio id="1"><input fixedSettings="YES"/><output fixedSettings=" No "/></audio></devices></domain>`) != nil {
		t.Fatal("case and surrounding space were marked")
	}
	if got := audiosWithoutFixedSettings(`<domain><devices><audio id="1"><input fixedSettings=""/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank input fixedSettings: %+v", got)
	}
	if got := audiosWithoutFixedSettings(`<domain><devices><audio id="2"><output fixedSettings="  "/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace output fixedSettings: %+v", got)
	}
	if got := audiosWithoutFixedSettings(`<domain><devices><audio><input fixedSettings="maybe"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("unknown fixedSettings: %+v", got)
	}
	if got := audiosWithoutFixedSettings(`<domain><devices><audio id="3"><input fixedSettings="1"/><output fixedSettings="true"/></audio></devices></domain>`); len(got) != 2 || got[0].Side != "input" || got[1].Side != "output" || got[0].ID != "3" || got[1].ID != "3" {
		t.Fatalf("both sides invalid: %+v", got)
	}
	if got := audiosWithoutFixedSettings(`<domain><devices><audio id="4" type="alsa"><input fixedSettings="yes"/><output fixedSettings="on"/></audio><audio id="8"><output fixedSettings="no"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "4" || got[0].Side != "output" {
		t.Fatalf("one invalid side among valid devices: %+v", got)
	}
	if audiosWithoutFixedSettings(`<domain><devices><audio id="1" fixedSettings="maybe"><input/></audio></devices></domain>`) != nil {
		t.Fatal("fixedSettings on the audio element was marked")
	}
	if audiosWithoutFixedSettings("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutFixedSettings("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioFixedSettings(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioFixedSettings": []missingAudioFixedSettings{{ID: "1", Side: "input"}, {Side: "output"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiofixedsettings", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备固定设置", "fixedSettings", "不改设备", "data-tip", "没有写明音频设备类型", "1", "输入", "未写标识", "输出", "yes 或 no"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pulseaudio", "maybe", `fixedSettings="on"`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a fixed-settings value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiofixedsettings", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些音频设备已填写") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "固定设置已写成 yes 或 no，没有填写 fixedSettings 的输入或输出，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
