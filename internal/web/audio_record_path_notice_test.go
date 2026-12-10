package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutRecordPath(t *testing.T) {
	if audiosWithoutRecordPath(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutRecordPath(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio element was marked")
	}
	if audiosWithoutRecordPath(`<domain><devices><audio id="1" type="file"></audio></devices></domain>`) != nil {
		t.Fatal("omitted path was marked")
	}
	if audiosWithoutRecordPath(`<domain><devices><audio id="1" type="file" path="/var/lib/libvirt/audio.wav"></audio></devices></domain>`) != nil {
		t.Fatal("absolute path was marked")
	}
	if audiosWithoutRecordPath(`<domain><devices><audio id="1" type=" FILE " path="/tmp/audio.wav"></audio></devices></domain>`) != nil {
		t.Fatal("typed file path was marked")
	}
	if got := audiosWithoutRecordPath(`<domain><devices><audio id="1" type="file" path=""></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("blank path: %+v", got)
	}
	if got := audiosWithoutRecordPath(`<domain><devices><audio id="2" type="file" path="  "></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" {
		t.Fatalf("whitespace path: %+v", got)
	}
	if got := audiosWithoutRecordPath(`<domain><devices><audio id="3" type="file" path=" /var/lib/libvirt/audio.wav"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "3" {
		t.Fatalf("padded path: %+v", got)
	}
	if got := audiosWithoutRecordPath(`<domain><devices><audio type="file" path="audio.wav"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" {
		t.Fatalf("relative path: %+v", got)
	}
	if got := audiosWithoutRecordPath(`<domain><devices><audio id="4" type="file" path="relative"></audio><audio id="5" type="file" path="/var/lib/libvirt/audio.wav&#10;extra"></audio></devices></domain>`); len(got) != 2 || got[0].ID != "4" || got[1].ID != "5" {
		t.Fatalf("relative and broken path: %+v", got)
	}
	if got := audiosWithoutRecordPath(`<domain><devices><audio id="6" type="file" path="yes"></audio><audio id="8" type="file" path="/tmp/audio.wav"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "6" {
		t.Fatalf("text and absolute mixed: %+v", got)
	}
	if audiosWithoutRecordPath(`<domain><devices><audio id="1" type="pulseaudio" path="maybe"></audio></devices></domain>`) != nil {
		t.Fatal("path on another backend was marked")
	}
	if audiosWithoutRecordPath(`<domain><devices><audio id="1" type="sdl" driver="alsa" path="maybe"></audio></devices></domain>`) != nil {
		t.Fatal("path on an SDL backend was marked")
	}
	if audiosWithoutRecordPath(`<domain><devices><audio id="1" type="file"><input path="maybe"/></audio></devices></domain>`) != nil {
		t.Fatal("path on input was marked")
	}
	if audiosWithoutRecordPath(`<domain><devices><audio id="1" type="file"><output><settings path="maybe"/></output></audio></devices></domain>`) != nil {
		t.Fatal("path on settings was marked")
	}
	if audiosWithoutRecordPath("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutRecordPath("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioRecordPath(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioRecordPaths": []missingAudioRecordPath{{ID: "1"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiorecordpath", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备记录路径", "path", "不改设备", "data-tip", "没有写明音频设备 SDL 驱动", "1", "未写标识", "绝对路径"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pulseaudio", "maybe", `path="yes"`, "audio.wav"} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a recording path via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiorecordpath", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些文件音频设备已填写 path") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "记录路径已写成绝对路径，没有填写 path 的文件音频设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
