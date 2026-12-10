package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutDSPPolicy(t *testing.T) {
	if audiosWithoutDSPPolicy(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutDSPPolicy(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio id was marked")
	}
	if audiosWithoutDSPPolicy(`<domain><devices><audio id="1" type="oss"><input tryPoll="yes"/></audio></devices></domain>`) != nil {
		t.Fatal("polling switch without dspPolicy was marked")
	}
	if audiosWithoutDSPPolicy(`<domain><devices><audio id="1" type="oss" dspPolicy="0"></audio></devices></domain>`) != nil {
		t.Fatal("zero was marked")
	}
	if audiosWithoutDSPPolicy(`<domain><devices><audio id="1" type=" OSS " dspPolicy="5"></audio></devices></domain>`) != nil {
		t.Fatal("case and a positive integer were marked")
	}
	if audiosWithoutDSPPolicy(`<domain><devices><audio id="1" type="oss" dspPolicy="-2"></audio></devices></domain>`) != nil {
		t.Fatal("negative integer was marked")
	}
	if got := audiosWithoutDSPPolicy(`<domain><devices><audio id="1" type="oss" dspPolicy=""></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("blank dspPolicy: %+v", got)
	}
	if got := audiosWithoutDSPPolicy(`<domain><devices><audio id="2" type="oss" dspPolicy="  "></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" {
		t.Fatalf("whitespace dspPolicy: %+v", got)
	}
	if got := audiosWithoutDSPPolicy(`<domain><devices><audio id="3" type="oss" dspPolicy=" 4"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "3" {
		t.Fatalf("padded integer: %+v", got)
	}
	if got := audiosWithoutDSPPolicy(`<domain><devices><audio type="oss" dspPolicy="maybe"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" {
		t.Fatalf("text dspPolicy: %+v", got)
	}
	if got := audiosWithoutDSPPolicy(`<domain><devices><audio id="4" type="oss" dspPolicy="1.5"></audio><audio id="5" type="oss" dspPolicy="+2"></audio></devices></domain>`); len(got) != 2 || got[0].ID != "4" || got[1].ID != "5" {
		t.Fatalf("fraction and explicit plus: %+v", got)
	}
	if got := audiosWithoutDSPPolicy(`<domain><devices><audio id="6" type="oss" dspPolicy="yes"></audio><audio id="8" type="oss" dspPolicy="7"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "6" {
		t.Fatalf("one invalid device among valid devices: %+v", got)
	}
	if audiosWithoutDSPPolicy(`<domain><devices><audio id="1" type="pulseaudio" dspPolicy="maybe"></audio></devices></domain>`) != nil {
		t.Fatal("dspPolicy on another backend was marked")
	}
	if audiosWithoutDSPPolicy(`<domain><devices><audio id="1" type="oss"><input dspPolicy="maybe"/></audio></devices></domain>`) != nil {
		t.Fatal("dspPolicy on input was marked")
	}
	if audiosWithoutDSPPolicy(`<domain><devices><audio id="1" type="oss"><output><settings dspPolicy="maybe"/></output></audio></devices></domain>`) != nil {
		t.Fatal("dspPolicy on settings was marked")
	}
	if audiosWithoutDSPPolicy("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutDSPPolicy("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioDSPPolicy(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioDSPPolicies": []missingAudioDSPPolicy{{ID: "1"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiodsppolicy", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备数字处理策略", "dspPolicy", "不改设备", "data-tip", "没有写明音频设备轮询开关", "1", "未写标识", "整数"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pulseaudio", "maybe", `dspPolicy="yes"`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered a digital processing policy via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudiodsppolicy", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 OSS 音频设备已填写 dspPolicy") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "数字处理策略已写成整数，没有填写 dspPolicy 的 OSS 音频设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
