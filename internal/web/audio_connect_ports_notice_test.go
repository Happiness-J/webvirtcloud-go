package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutConnectPorts(t *testing.T) {
	if audiosWithoutConnectPorts(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutConnectPorts(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio element was marked")
	}
	if audiosWithoutConnectPorts(`<domain><devices><audio id="1" type="jack"></audio></devices></domain>`) != nil {
		t.Fatal("omitted connectPorts was marked")
	}
	if audiosWithoutConnectPorts(`<domain><devices><audio id="1" type="jack"><input connectPorts="system:playback_1"/></audio></devices></domain>`) != nil {
		t.Fatal("named input ports were marked")
	}
	if audiosWithoutConnectPorts(`<domain><devices><audio id="1" type=" JACK "><output connectPorts="system:capture_1"/></audio></devices></domain>`) != nil {
		t.Fatal("typed jack ports were marked")
	}
	if got := audiosWithoutConnectPorts(`<domain><devices><audio id="1" type="jack"><input connectPorts=""/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank input ports: %+v", got)
	}
	if got := audiosWithoutConnectPorts(`<domain><devices><audio id="2" type="jack"><output connectPorts="  "></output></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace output ports: %+v", got)
	}
	if got := audiosWithoutConnectPorts(`<domain><devices><audio type="jack"><input connectPorts="&#10;"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("newline ports: %+v", got)
	}
	if got := audiosWithoutConnectPorts(`<domain><devices><audio id="4" type="jack"><input connectPorts="system:playback_1"/><output connectPorts=""/></audio><audio id="5" type="jack"><output connectPorts="  "/></audio></devices></domain>`); len(got) != 2 || got[0].ID != "4" || got[0].Side != "output" || got[1].ID != "5" || got[1].Side != "output" {
		t.Fatalf("mixed blank ports: %+v", got)
	}
	if got := audiosWithoutConnectPorts(`<domain><devices><audio id="6" type="jack"><input connectPorts=""/><output connectPorts="system:capture_1"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "6" || got[0].Side != "input" {
		t.Fatalf("blank and named mixed: %+v", got)
	}
	if audiosWithoutConnectPorts(`<domain><devices><audio id="1" type="alsa"><input connectPorts=""/></audio></devices></domain>`) != nil {
		t.Fatal("connectPorts on another backend was marked")
	}
	if audiosWithoutConnectPorts(`<domain><devices><audio id="1" type="sdl" driver="alsa"><input connectPorts=""/></audio></devices></domain>`) != nil {
		t.Fatal("connectPorts on SDL was marked")
	}
	if audiosWithoutConnectPorts(`<domain><devices><audio id="1" type="jack" connectPorts=""><input/></audio></devices></domain>`) != nil {
		t.Fatal("connectPorts on the jack audio element was marked")
	}
	if audiosWithoutConnectPorts(`<domain><devices><audio id="1" type="pulseaudio"><input connectPorts=""/></audio></devices></domain>`) != nil {
		t.Fatal("connectPorts on pulseaudio was marked")
	}
	if audiosWithoutConnectPorts(`<domain><devices><audio id="1" type="jack"><input><settings connectPorts=""/></input></audio></devices></domain>`) != nil {
		t.Fatal("connectPorts on settings was marked")
	}
	if audiosWithoutConnectPorts("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutConnectPorts("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioConnectPorts(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioConnectPorts": []missingAudioConnectPorts{{ID: "1", Side: "input"}, {Side: "output"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudioconnectports", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备连接端口", "connectPorts", "不改设备", "data-tip", "没有写明音频设备 SDL 驱动", "1", "未写标识", "input", "output"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"system:playback_1", `connectPorts=""`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a port expression via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudioconnectports", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 JACK 音频设备已填写 connectPorts") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "连接端口已填写，没有填写 connectPorts 的 JACK 音频设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
