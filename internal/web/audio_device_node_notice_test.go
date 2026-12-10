package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutDeviceNode(t *testing.T) {
	if audiosWithoutDeviceNode(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutDeviceNode(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio element was marked")
	}
	if audiosWithoutDeviceNode(`<domain><devices><audio id="1" type="alsa"></audio></devices></domain>`) != nil {
		t.Fatal("omitted dev was marked")
	}
	if audiosWithoutDeviceNode(`<domain><devices><audio id="1" type="alsa"><input dev="/dev/dsp0"/></audio></devices></domain>`) != nil {
		t.Fatal("absolute input node was marked")
	}
	if audiosWithoutDeviceNode(`<domain><devices><audio id="1" type=" OSS "><output dev="/dev/dsp1"/></audio></devices></domain>`) != nil {
		t.Fatal("typed OSS output node was marked")
	}
	if got := audiosWithoutDeviceNode(`<domain><devices><audio id="1" type="alsa"><input dev=""/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank dev: %+v", got)
	}
	if got := audiosWithoutDeviceNode(`<domain><devices><audio id="2" type="oss"><output dev="  "></output></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace dev: %+v", got)
	}
	if got := audiosWithoutDeviceNode(`<domain><devices><audio id="3" type="alsa"><input dev=" /dev/dsp0"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "3" || got[0].Side != "input" {
		t.Fatalf("padded dev: %+v", got)
	}
	if got := audiosWithoutDeviceNode(`<domain><devices><audio type="oss"><input dev="dsp0"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("relative dev: %+v", got)
	}
	if got := audiosWithoutDeviceNode(`<domain><devices><audio id="4" type="alsa"><output dev="/dev/dsp0&#10;extra"/></audio><audio id="5" type="oss"><input dev="/dev/dsp1"/><output dev="relative"/></audio></devices></domain>`); len(got) != 2 || got[0].ID != "4" || got[0].Side != "output" || got[1].ID != "5" || got[1].Side != "output" {
		t.Fatalf("broken and mixed nodes: %+v", got)
	}
	if got := audiosWithoutDeviceNode(`<domain><devices><audio id="6" type="alsa"><input dev="yes"/><output dev="/dev/dsp0"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "6" || got[0].Side != "input" {
		t.Fatalf("text and absolute mixed: %+v", got)
	}
	if audiosWithoutDeviceNode(`<domain><devices><audio id="1" type="pulseaudio"><input dev="maybe"/></audio></devices></domain>`) != nil {
		t.Fatal("dev on another backend was marked")
	}
	if audiosWithoutDeviceNode(`<domain><devices><audio id="1" type="sdl" driver="alsa"><input dev="maybe"/></audio></devices></domain>`) != nil {
		t.Fatal("dev on SDL was marked")
	}
	if audiosWithoutDeviceNode(`<domain><devices><audio id="1" type="alsa" dev="maybe"><input/></audio></devices></domain>`) != nil {
		t.Fatal("dev on the audio element was marked")
	}
	if audiosWithoutDeviceNode(`<domain><devices><audio id="1" type="oss"><input><settings dev="maybe"/></input></audio></devices></domain>`) != nil {
		t.Fatal("dev on settings was marked")
	}
	if audiosWithoutDeviceNode("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutDeviceNode("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioDeviceNode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioDeviceNodes": []missingAudioDeviceNode{{ID: "1", Side: "input"}, {Side: "output"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiodevicenode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备节点", "dev", "不改设备", "data-tip", "没有写明音频设备 SDL 驱动", "1", "未写标识", "input", "output", "绝对路径"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"/dev/dsp0", "maybe", `dev="yes"`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a device node via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiodevicenode", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 ALSA 或 OSS 音频设备已填写 dev") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "设备节点已写成绝对路径，没有填写 dev 的 ALSA 或 OSS 音频设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
