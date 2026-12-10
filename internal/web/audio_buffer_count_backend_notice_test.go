package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutBufferCountBackend(t *testing.T) {
	if audiosWithoutBufferCountBackend(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutBufferCountBackend(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio element was marked")
	}
	if audiosWithoutBufferCountBackend(`<domain><devices><audio id="1" type="sdl"></audio></devices></domain>`) != nil {
		t.Fatal("omitted bufferCount was marked")
	}
	if audiosWithoutBufferCountBackend(`<domain><devices><audio id="1" type="coreaudio"><input bufferCount="0"/></audio></devices></domain>`) != nil {
		t.Fatal("zero input bufferCount was marked")
	}
	if audiosWithoutBufferCountBackend(`<domain><devices><audio id="1" type=" OSS "><output bufferCount="4"></output></audio></devices></domain>`) != nil {
		t.Fatal("typed output bufferCount was marked")
	}
	if got := audiosWithoutBufferCountBackend(`<domain><devices><audio id="1" type="sdl"><input bufferCount=""/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank input bufferCount: %+v", got)
	}
	if got := audiosWithoutBufferCountBackend(`<domain><devices><audio id="2" type="coreaudio"><output bufferCount="  "></output></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace output bufferCount: %+v", got)
	}
	if got := audiosWithoutBufferCountBackend(`<domain><devices><audio type="oss"><input bufferCount="-1"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("negative bufferCount without id: %+v", got)
	}
	if got := audiosWithoutBufferCountBackend(`<domain><devices><audio id="3" type="sdl"><output bufferCount="1.5"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "3" || got[0].Side != "output" {
		t.Fatalf("fractional bufferCount: %+v", got)
	}
	if got := audiosWithoutBufferCountBackend(`<domain><devices><audio id="4" type="coreaudio"><input bufferCount="abc"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "4" || got[0].Side != "input" {
		t.Fatalf("text bufferCount: %+v", got)
	}
	if got := audiosWithoutBufferCountBackend(`<domain><devices><audio id="5" type="oss"><output bufferCount=" 12 "/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "5" || got[0].Side != "output" {
		t.Fatalf("padded bufferCount: %+v", got)
	}
	if got := audiosWithoutBufferCountBackend(`<domain><devices><audio id="6" type="sdl"><input bufferCount="4"/><output bufferCount=""/></audio><audio id="7" type="coreaudio"><output bufferCount="no"></output></audio></devices></domain>`); len(got) != 2 || got[0].ID != "6" || got[0].Side != "output" || got[1].ID != "7" || got[1].Side != "output" {
		t.Fatalf("mixed buffer counts: %+v", got)
	}
	if audiosWithoutBufferCountBackend(`<domain><devices><audio id="1" type="pulseaudio"><input bufferCount=""/></audio></devices></domain>`) != nil {
		t.Fatal("bufferCount on another backend was marked")
	}
	if audiosWithoutBufferCountBackend(`<domain><devices><audio id="1" type="jack"><input bufferCount="-1"/></audio></devices></domain>`) != nil {
		t.Fatal("bufferCount on jack was marked")
	}
	if audiosWithoutBufferCountBackend(`<domain><devices><audio id="1" type="sdl" bufferCount=""><input bufferLength="512"/></audio></devices></domain>`) != nil {
		t.Fatal("bufferCount on the audio element was marked")
	}
	if audiosWithoutBufferCountBackend(`<domain><devices><audio id="1" type="alsa"><input bufferCount=""/></audio></devices></domain>`) != nil {
		t.Fatal("bufferCount on alsa was marked")
	}
	if audiosWithoutBufferCountBackend(`<domain><devices><audio id="1" type="coreaudio"><input><settings bufferCount=""/></input></audio></devices></domain>`) != nil {
		t.Fatal("bufferCount on settings was marked")
	}
	if audiosWithoutBufferCountBackend("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutBufferCountBackend("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioBufferCountBackend(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioBufferCountBackends": []missingAudioBufferCountBackend{{ID: "1", Side: "input"}, {Side: "output"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiobuffercountbackend", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备缓冲个数后端", "bufferCount", "不改设备", "data-tip", "没有写明音频设备缓冲个数", "非负整数", "1", "未写标识", "输入", "输出"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pulseaudio", "many", `bufferCount="two"`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a buffer count value via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiobuffercountbackend", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 CoreAudio、OSS 或 SDL 音频设备已填写") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "缓冲个数已写成非负整数，没有填写 bufferCount 的 CoreAudio、OSS 或 SDL 输入或输出，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
