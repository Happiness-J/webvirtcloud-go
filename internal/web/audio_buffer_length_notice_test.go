package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutBufferLength(t *testing.T) {
	if audiosWithoutBufferLength(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutBufferLength(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio id was marked")
	}
	if audiosWithoutBufferLength(`<domain><devices><audio id="1" type="spice"></audio></devices></domain>`) != nil {
		t.Fatal("audio type without bufferLength was marked")
	}
	if audiosWithoutBufferLength(`<domain><devices><audio id="1" type="pulseaudio"><input/><output bufferLength="512"/></audio></devices></domain>`) != nil {
		t.Fatal("omitted bufferLength was marked")
	}
	if audiosWithoutBufferLength(`<domain><devices><audio id="1"><input bufferLength="1"/><output bufferLength="0"/></audio></devices></domain>`) != nil {
		t.Fatal("non-negative buffer lengths were marked")
	}
	if got := audiosWithoutBufferLength(`<domain><devices><audio id="5"><input bufferLength=" 2 "/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "5" || got[0].Side != "input" {
		t.Fatalf("padded bufferLength: %+v", got)
	}
	if got := audiosWithoutBufferLength(`<domain><devices><audio id="1"><input bufferLength=""/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank input bufferLength: %+v", got)
	}
	if got := audiosWithoutBufferLength(`<domain><devices><audio id="2"><output bufferLength="  "/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace output bufferLength: %+v", got)
	}
	if got := audiosWithoutBufferLength(`<domain><devices><audio><input bufferLength="many"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("text bufferLength: %+v", got)
	}
	if got := audiosWithoutBufferLength(`<domain><devices><audio id="3"><input bufferLength="-1"/><output bufferLength="1.5"/></audio></devices></domain>`); len(got) != 2 || got[0].Side != "input" || got[1].Side != "output" || got[0].ID != "3" || got[1].ID != "3" {
		t.Fatalf("negative and fractional bufferLength: %+v", got)
	}
	if got := audiosWithoutBufferLength(`<domain><devices><audio id="4" type="alsa"><input bufferLength="2"/><output bufferLength="two"/></audio><audio id="8"><output bufferLength="4"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "4" || got[0].Side != "output" {
		t.Fatalf("one invalid side among valid devices: %+v", got)
	}
	if audiosWithoutBufferLength(`<domain><devices><audio id="1" bufferLength="maybe"><input/></audio></devices></domain>`) != nil {
		t.Fatal("bufferLength on the audio element was marked")
	}
	if audiosWithoutBufferLength("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutBufferLength("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioBufferLength(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioBufferLengths": []missingAudioBufferLength{{ID: "1", Side: "input"}, {Side: "output"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiobufferlength", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备缓冲长度", "bufferLength", "不改设备", "data-tip", "没有写明音频设备类型", "1", "输入", "未写标识", "输出", "非负整数"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pulseaudio", "many", `bufferLength="two"`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a buffer length via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiobufferlength", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些音频设备已填写") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "缓冲长度已写成非负整数，没有填写 bufferLength 的输入或输出，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
