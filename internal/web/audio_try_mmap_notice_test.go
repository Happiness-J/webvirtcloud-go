package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutTryMMap(t *testing.T) {
	if audiosWithoutTryMMap(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutTryMMap(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio id was marked")
	}
	if audiosWithoutTryMMap(`<domain><devices><audio id="1" type="oss"><input tryPoll="yes"/></audio></devices></domain>`) != nil {
		t.Fatal("polling switch without tryMMap was marked")
	}
	if audiosWithoutTryMMap(`<domain><devices><audio id="1" type="oss" tryMMap="yes"></audio></devices></domain>`) != nil {
		t.Fatal("yes was marked")
	}
	if audiosWithoutTryMMap(`<domain><devices><audio id="1" type=" OSS " tryMMap=" No "></audio></devices></domain>`) != nil {
		t.Fatal("case and surrounding space were marked")
	}
	if got := audiosWithoutTryMMap(`<domain><devices><audio id="1" type="oss" tryMMap=""></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("blank tryMMap: %+v", got)
	}
	if got := audiosWithoutTryMMap(`<domain><devices><audio id="2" type="oss" tryMMap="  "></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" {
		t.Fatalf("whitespace tryMMap: %+v", got)
	}
	if got := audiosWithoutTryMMap(`<domain><devices><audio type="oss" tryMMap="maybe"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" {
		t.Fatalf("text tryMMap: %+v", got)
	}
	if got := audiosWithoutTryMMap(`<domain><devices><audio id="3" type="oss" tryMMap="1"></audio><audio id="4" type="oss" tryMMap="on"></audio></devices></domain>`); len(got) != 2 || got[0].ID != "3" || got[1].ID != "4" {
		t.Fatalf("numeric and on tryMMap: %+v", got)
	}
	if got := audiosWithoutTryMMap(`<domain><devices><audio id="5" type="oss" tryMMap="true"></audio><audio id="8" type="oss" tryMMap="no"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "5" {
		t.Fatalf("one invalid device among valid devices: %+v", got)
	}
	if audiosWithoutTryMMap(`<domain><devices><audio id="1" type="pulseaudio" tryMMap="maybe"></audio></devices></domain>`) != nil {
		t.Fatal("tryMMap on another backend was marked")
	}
	if audiosWithoutTryMMap(`<domain><devices><audio id="1" type="oss"><input tryMMap="maybe"/></audio></devices></domain>`) != nil {
		t.Fatal("tryMMap on input was marked")
	}
	if audiosWithoutTryMMap(`<domain><devices><audio id="1" type="oss"><output><settings tryMMap="maybe"/></output></audio></devices></domain>`) != nil {
		t.Fatal("tryMMap on settings was marked")
	}
	if audiosWithoutTryMMap("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutTryMMap("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioTryMMap(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioTryMMaps": []missingAudioTryMMap{{ID: "1"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiotrymmap", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备内存映射", "tryMMap", "不改设备", "data-tip", "没有写明音频设备轮询开关", "1", "未写标识", "yes", "no"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pulseaudio", "maybe", `tryMMap="true"`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a memory mapping switch via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiotrymmap", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些音频设备已填写") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "内存映射已写成 yes 或 no，没有填写 tryMMap 的 OSS 音频设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
