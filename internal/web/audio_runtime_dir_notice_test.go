package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutRuntimeDir(t *testing.T) {
	if audiosWithoutRuntimeDir(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutRuntimeDir(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio element was marked")
	}
	if audiosWithoutRuntimeDir(`<domain><devices><audio id="1" type="pipewire"></audio></devices></domain>`) != nil {
		t.Fatal("omitted runtimeDir was marked")
	}
	if audiosWithoutRuntimeDir(`<domain><devices><audio id="1" type="pipewire" runtimeDir="/run/user/1000"></audio></devices></domain>`) != nil {
		t.Fatal("absolute runtimeDir was marked")
	}
	if audiosWithoutRuntimeDir(`<domain><devices><audio id="1" type=" PipeWire " runtimeDir="/tmp/pipewire"></audio></devices></domain>`) != nil {
		t.Fatal("typed PipeWire runtimeDir was marked")
	}
	if got := audiosWithoutRuntimeDir(`<domain><devices><audio id="1" type="pipewire" runtimeDir=""></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("blank runtimeDir: %+v", got)
	}
	if got := audiosWithoutRuntimeDir(`<domain><devices><audio id="2" type="pipewire" runtimeDir="  "></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" {
		t.Fatalf("whitespace runtimeDir: %+v", got)
	}
	if got := audiosWithoutRuntimeDir(`<domain><devices><audio id="3" type="pipewire" runtimeDir=" /run/user/1000"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "3" {
		t.Fatalf("padded runtimeDir: %+v", got)
	}
	if got := audiosWithoutRuntimeDir(`<domain><devices><audio type="pipewire" runtimeDir="run/user/1000"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" {
		t.Fatalf("relative runtimeDir: %+v", got)
	}
	if got := audiosWithoutRuntimeDir(`<domain><devices><audio id="4" type="pipewire" runtimeDir="relative"></audio><audio id="5" type="pipewire" runtimeDir="/run/user/1000&#10;extra"></audio></devices></domain>`); len(got) != 2 || got[0].ID != "4" || got[1].ID != "5" {
		t.Fatalf("relative and broken runtimeDir: %+v", got)
	}
	if got := audiosWithoutRuntimeDir(`<domain><devices><audio id="6" type="pipewire" runtimeDir="yes"></audio><audio id="8" type="pipewire" runtimeDir="/var/run/pipewire"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "6" {
		t.Fatalf("text and absolute mixed: %+v", got)
	}
	if audiosWithoutRuntimeDir(`<domain><devices><audio id="1" type="pulseaudio" runtimeDir="maybe"></audio></devices></domain>`) != nil {
		t.Fatal("runtimeDir on another backend was marked")
	}
	if audiosWithoutRuntimeDir(`<domain><devices><audio id="1" type="pipewire"><input runtimeDir="maybe"/></audio></devices></domain>`) != nil {
		t.Fatal("runtimeDir on input was marked")
	}
	if audiosWithoutRuntimeDir(`<domain><devices><audio id="1" type="pipewire"><output><settings runtimeDir="maybe"/></output></audio></devices></domain>`) != nil {
		t.Fatal("runtimeDir on settings was marked")
	}
	if audiosWithoutRuntimeDir("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutRuntimeDir("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioRuntimeDir(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioRuntimeDirs": []missingAudioRuntimeDir{{ID: "1"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudioruntimedir", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备运行目录", "runtimeDir", "不改设备", "data-tip", "没有写明音频设备类型", "1", "未写标识", "绝对路径"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pulseaudio", "maybe", `runtimeDir="yes"`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a runtime directory via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudioruntimedir", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 PipeWire 音频设备已填写 runtimeDir") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "运行目录已写成绝对路径，没有填写 runtimeDir 的 PipeWire 音频设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
