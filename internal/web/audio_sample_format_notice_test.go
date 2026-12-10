package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutSampleFormat(t *testing.T) {
	if audiosWithoutSampleFormat(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutSampleFormat(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio id was marked")
	}
	if audiosWithoutSampleFormat(`<domain><devices><audio id="1" type="spice"><input><settings channels="2"/></input></audio></devices></domain>`) != nil {
		t.Fatal("sample channels without format was marked")
	}
	if audiosWithoutSampleFormat(`<domain><devices><audio id="1"><input><settings frequency="44100"/></input><output><settings format="s16"/></output></audio></devices></domain>`) != nil {
		t.Fatal("omitted format was marked")
	}
	if audiosWithoutSampleFormat(`<domain><devices><audio id="1"><input><settings format="s8"/></input><output><settings format="u8"/></output></audio><audio id="2"><input><settings format="s16"/></input><output><settings format="u16"/></output></audio><audio id="3"><input><settings format="s32"/></input><output><settings format="u32"/></output></audio><audio id="4"><output><settings format="f32"/></output></audio></devices></domain>`) != nil {
		t.Fatal("known formats were marked")
	}
	if got := audiosWithoutSampleFormat(`<domain><devices><audio id="5"><input><settings format=" s16 "/></input></audio></devices></domain>`); len(got) != 1 || got[0].ID != "5" || got[0].Side != "input" {
		t.Fatalf("padded format: %+v", got)
	}
	if got := audiosWithoutSampleFormat(`<domain><devices><audio id="1"><input><settings format=""/></input></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank input format: %+v", got)
	}
	if got := audiosWithoutSampleFormat(`<domain><devices><audio id="2"><output><settings format="  "/></output></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace output format: %+v", got)
	}
	if got := audiosWithoutSampleFormat(`<domain><devices><audio><input><settings format="S16"/></input></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("uppercase format: %+v", got)
	}
	if got := audiosWithoutSampleFormat(`<domain><devices><audio id="3"><input><settings format="float"/></input><output><settings format="s24"/></output></audio></devices></domain>`); len(got) != 2 || got[0].Side != "input" || got[1].Side != "output" || got[0].ID != "3" || got[1].ID != "3" {
		t.Fatalf("unknown formats: %+v", got)
	}
	if got := audiosWithoutSampleFormat(`<domain><devices><audio id="4" type="alsa"><input><settings format="s16"/></input><output><settings format="pcm"/></output></audio><audio id="8"><output><settings format="f32"/></output></audio></devices></domain>`); len(got) != 1 || got[0].ID != "4" || got[0].Side != "output" {
		t.Fatalf("one invalid side among valid devices: %+v", got)
	}
	if audiosWithoutSampleFormat(`<domain><devices><audio id="1" format="pcm"><input/></audio></devices></domain>`) != nil {
		t.Fatal("format on the audio element was marked")
	}
	if audiosWithoutSampleFormat(`<domain><devices><audio id="1"><input format="pcm"/></audio></devices></domain>`) != nil {
		t.Fatal("format on the side element was marked")
	}
	if audiosWithoutSampleFormat("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutSampleFormat("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioSampleFormat(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioSampleFormats": []missingAudioSampleFormat{{ID: "1", Side: "input"}, {Side: "output"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiosampleformat", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备采样格式", "format", "不改设备", "data-tip", "没有写明音频设备类型", "s8", "f32", "1", "输入", "未写标识", "输出"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pulseaudio", "pcm", `format="s24"`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a sample format via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiosampleformat", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些音频设备已填写") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "采样格式已是 s8、u8、s16、u16、s32、u32 或 f32，没有填写 settings format 的输入或输出，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
