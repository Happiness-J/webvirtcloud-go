package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutClientName(t *testing.T) {
	if audiosWithoutClientName(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutClientName(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio element was marked")
	}
	if audiosWithoutClientName(`<domain><devices><audio id="1" type="jack"></audio></devices></domain>`) != nil {
		t.Fatal("omitted clientName was marked")
	}
	if audiosWithoutClientName(`<domain><devices><audio id="1" type="jack"><input clientName="guest"/></audio></devices></domain>`) != nil {
		t.Fatal("named input client was marked")
	}
	if audiosWithoutClientName(`<domain><devices><audio id="1" type=" JACK "><output clientName="guest"/></audio></devices></domain>`) != nil {
		t.Fatal("typed jack client was marked")
	}
	if got := audiosWithoutClientName(`<domain><devices><audio id="1" type="jack"><input clientName=""/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank input client: %+v", got)
	}
	if got := audiosWithoutClientName(`<domain><devices><audio id="2" type="jack"><output clientName="  "></output></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace output client: %+v", got)
	}
	if got := audiosWithoutClientName(`<domain><devices><audio type="jack"><input clientName="&#10;"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("newline client: %+v", got)
	}
	if got := audiosWithoutClientName(`<domain><devices><audio id="4" type="jack"><input clientName="guest"/><output clientName=""/></audio><audio id="5" type="jack"><output clientName="  "/></audio></devices></domain>`); len(got) != 2 || got[0].ID != "4" || got[0].Side != "output" || got[1].ID != "5" || got[1].Side != "output" {
		t.Fatalf("mixed blank clients: %+v", got)
	}
	if got := audiosWithoutClientName(`<domain><devices><audio id="6" type="jack"><input clientName=""/><output clientName="guest"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "6" || got[0].Side != "input" {
		t.Fatalf("blank and named mixed: %+v", got)
	}
	if audiosWithoutClientName(`<domain><devices><audio id="1" type="alsa"><input clientName=""/></audio></devices></domain>`) != nil {
		t.Fatal("clientName on another backend was marked")
	}
	if audiosWithoutClientName(`<domain><devices><audio id="1" type="sdl" driver="alsa"><input clientName=""/></audio></devices></domain>`) != nil {
		t.Fatal("clientName on SDL was marked")
	}
	if audiosWithoutClientName(`<domain><devices><audio id="1" type="jack" clientName=""><input/></audio></devices></domain>`) != nil {
		t.Fatal("clientName on the jack audio element was marked")
	}
	if audiosWithoutClientName(`<domain><devices><audio id="1" type="pulseaudio"><input clientName=""/></audio></devices></domain>`) != nil {
		t.Fatal("clientName on pulseaudio was marked")
	}
	if audiosWithoutClientName(`<domain><devices><audio id="1" type="jack"><input><settings clientName=""/></input></audio></devices></domain>`) != nil {
		t.Fatal("clientName on settings was marked")
	}
	if audiosWithoutClientName("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutClientName("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioClientName(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioClientNames": []missingAudioClientName{{ID: "1", Side: "input"}, {Side: "output"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudioclientname", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备客户端名", "clientName", "不改设备", "data-tip", "没有写明音频设备 SDL 驱动", "1", "未写标识", "input", "output"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"guest", `clientName=""`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a client name via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudioclientname", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 JACK 音频设备已填写 clientName") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "客户端名已填写，没有填写 clientName 的 JACK 音频设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
