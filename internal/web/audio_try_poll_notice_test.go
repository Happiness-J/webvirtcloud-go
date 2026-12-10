package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutTryPoll(t *testing.T) {
	if audiosWithoutTryPoll(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutTryPoll(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio id was marked")
	}
	if audiosWithoutTryPoll(`<domain><devices><audio id="1" type="oss"><input mixingEngine="yes"/></audio></devices></domain>`) != nil {
		t.Fatal("audio type without tryPoll was marked")
	}
	if audiosWithoutTryPoll(`<domain><devices><audio id="1" type="oss"><input/><output tryPoll="yes"/></audio></devices></domain>`) != nil {
		t.Fatal("omitted tryPoll was marked")
	}
	if audiosWithoutTryPoll(`<domain><devices><audio id="1" type="oss"><input tryPoll="yes"/><output tryPoll="no"/></audio></devices></domain>`) != nil {
		t.Fatal("yes and no were marked")
	}
	if audiosWithoutTryPoll(`<domain><devices><audio id="1" type="oss"><input tryPoll="YES"/><output tryPoll=" No "/></audio></devices></domain>`) != nil {
		t.Fatal("case and surrounding space were marked")
	}
	if got := audiosWithoutTryPoll(`<domain><devices><audio id="1" type="oss"><input tryPoll=""/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" || got[0].Side != "input" {
		t.Fatalf("blank input tryPoll: %+v", got)
	}
	if got := audiosWithoutTryPoll(`<domain><devices><audio id="2" type="oss"><output tryPoll="  "/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" || got[0].Side != "output" {
		t.Fatalf("whitespace output tryPoll: %+v", got)
	}
	if got := audiosWithoutTryPoll(`<domain><devices><audio type="oss"><input tryPoll="maybe"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" || got[0].Side != "input" {
		t.Fatalf("text tryPoll: %+v", got)
	}
	if got := audiosWithoutTryPoll(`<domain><devices><audio id="3" type="oss"><input tryPoll="1"/><output tryPoll="on"/></audio></devices></domain>`); len(got) != 2 || got[0].Side != "input" || got[1].Side != "output" || got[0].ID != "3" || got[1].ID != "3" {
		t.Fatalf("numeric and on tryPoll: %+v", got)
	}
	if got := audiosWithoutTryPoll(`<domain><devices><audio id="4" type="oss"><input tryPoll="yes"/><output tryPoll="true"/></audio><audio id="8" type="oss"><output tryPoll="no"/></audio></devices></domain>`); len(got) != 1 || got[0].ID != "4" || got[0].Side != "output" {
		t.Fatalf("one invalid side among valid devices: %+v", got)
	}
	if audiosWithoutTryPoll(`<domain><devices><audio id="1" type="pulseaudio"><input tryPoll="maybe"/></audio></devices></domain>`) == nil {
		t.Fatal("present invalid tryPoll on another backend was not marked")
	}
	if audiosWithoutTryPoll(`<domain><devices><audio id="1" tryPoll="maybe" type="oss"><input/></audio></devices></domain>`) != nil {
		t.Fatal("tryPoll on the audio element was marked")
	}
	if audiosWithoutTryPoll(`<domain><devices><audio id="1" type="oss"><input><settings tryPoll="maybe"/></input></audio></devices></domain>`) != nil {
		t.Fatal("tryPoll on settings was marked")
	}
	if audiosWithoutTryPoll("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutTryPoll("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioTryPoll(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioTryPolls": []missingAudioTryPoll{{ID: "1", Side: "input"}, {Side: "output"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiotrypoll", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备轮询开关", "tryPoll", "不改设备", "data-tip", "没有写明音频设备类型", "1", "输入", "未写标识", "输出", "yes", "no"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pulseaudio", "maybe", `tryPoll="true"`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a polling switch via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiotrypoll", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些音频设备已填写") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "轮询开关已写成 yes 或 no，没有填写 tryPoll 的输入或输出，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
