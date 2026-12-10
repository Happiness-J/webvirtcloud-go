package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutBufferCount(t *testing.T) {
	if audiosWithoutBufferCount(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutBufferCount(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio id was marked")
	}
	if audiosWithoutBufferCount(`<domain><devices><audio id="1" type="coreaudio"><input bufferLength="512"/></audio></devices></domain>`) != nil {
		t.Fatal("buffer length without bufferCount was marked")
	}
	if audiosWithoutBufferCount(`<domain><devices><audio id="1" type="oss"><input bufferCount="4"/><output bufferCount="0"/></audio></devices></domain>`) != nil {
		t.Fatal("non-negative buffer counts were marked")
	}
	if got := audiosWithoutBufferCount(`<domain><devices><audio id="5" type="sdl"><input bufferCount=" 8 "/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "5" || got[0].Side != "input" {
		t.Fatalf("padded bufferCount: %+v", got)
	}
	if got := audiosWithoutBufferCount(`<domain><devices><audio id="1" type="coreaudio"><input bufferCount=""/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank input bufferCount: %+v", got)
	}
	if got := audiosWithoutBufferCount(`<domain><devices><audio id="2" type="oss"><output bufferCount="  "/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace output bufferCount: %+v", got)
	}
	if got := audiosWithoutBufferCount(`<domain><devices><audio type="sdl"><input bufferCount="many"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("text bufferCount: %+v", got)
	}
	if got := audiosWithoutBufferCount(`<domain><devices><audio id="3" type="coreaudio"><input bufferCount="-1"/><output bufferCount="1.5"/></audio></devices></domain>`); len(got) != 2 || got[0].Side != "input" || got[1].Side != "output" || got[0].ID != "3" || got[1].ID != "3" {
		t.Fatalf("negative and fractional bufferCount: %+v", got)
	}
	if got := audiosWithoutBufferCount(`<domain><devices><audio id="4" type="oss"><input bufferCount="2"/><output bufferCount="two"/></audio><audio id="8" type="sdl"><output bufferCount="4"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "4" || got[0].Side != "output" {
		t.Fatalf("one invalid side among valid devices: %+v", got)
	}
	if audiosWithoutBufferCount(`<domain><devices><audio id="1" type="pulseaudio"><input bufferCount="maybe"/></audio></devices></domain>`) == nil {
		t.Fatal("present invalid bufferCount on another backend was not marked")
	}
	if audiosWithoutBufferCount(`<domain><devices><audio id="1" bufferCount="maybe" type="coreaudio"><input/></audio></devices></domain>`) != nil {
		t.Fatal("bufferCount on the audio element was marked")
	}
	if audiosWithoutBufferCount(`<domain><devices><audio id="1" type="sdl"><input><settings bufferCount="maybe"/></input></audio></devices></domain>`) != nil {
		t.Fatal("bufferCount on settings was marked")
	}
	if audiosWithoutBufferCount("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutBufferCount("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioBufferCount(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioBufferCounts": []missingAudioBufferCount{{ID: "1", Side: "input"}, {Side: "output"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiobuffercount", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备缓冲个数", "bufferCount", "不改设备", "data-tip", "没有写明音频设备缓冲长度", "1", "输入", "未写标识", "输出", "非负整数"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pulseaudio", "many", `bufferCount="two"`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a buffer count via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiobuffercount", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些音频设备已填写") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "缓冲个数已写成非负整数，没有填写 bufferCount 的输入或输出，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
