package web

import (
	"os"
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestAudiosWithoutExclusive(t *testing.T) {
	if audiosWithoutExclusive(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("domain without audio was marked")
	}
	if audiosWithoutExclusive(`<domain><devices><sound model="ich9"><audio id="1"></audio></sound></devices></domain>`) != nil {
		t.Fatal("sound audio id was marked")
	}
	if audiosWithoutExclusive(`<domain><devices><audio id="1" type="oss"><input tryPoll="yes"/></audio></devices></domain>`) != nil {
		t.Fatal("polling switch without exclusive was marked")
	}
	if audiosWithoutExclusive(`<domain><devices><audio id="1" type="oss" exclusive="yes"></audio></devices></domain>`) != nil {
		t.Fatal("yes was marked")
	}
	if audiosWithoutExclusive(`<domain><devices><audio id="1" type=" OSS " exclusive=" No "></audio></devices></domain>`) != nil {
		t.Fatal("case and surrounding space were marked")
	}
	if got := audiosWithoutExclusive(`<domain><devices><audio id="1" type="oss" exclusive=""></audio></devices></domain>`); len(got) != 1 || got[0].ID != "1" {
		t.Fatalf("blank exclusive: %+v", got)
	}
	if got := audiosWithoutExclusive(`<domain><devices><audio id="2" type="oss" exclusive="  "></audio></devices></domain>`); len(got) != 1 || got[0].ID != "2" {
		t.Fatalf("whitespace exclusive: %+v", got)
	}
	if got := audiosWithoutExclusive(`<domain><devices><audio type="oss" exclusive="maybe"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "" {
		t.Fatalf("text exclusive: %+v", got)
	}
	if got := audiosWithoutExclusive(`<domain><devices><audio id="3" type="oss" exclusive="1"></audio><audio id="4" type="oss" exclusive="on"></audio></devices></domain>`); len(got) != 2 || got[0].ID != "3" || got[1].ID != "4" {
		t.Fatalf("numeric and on exclusive: %+v", got)
	}
	if got := audiosWithoutExclusive(`<domain><devices><audio id="5" type="oss" exclusive="true"></audio><audio id="8" type="oss" exclusive="no"></audio></devices></domain>`); len(got) != 1 || got[0].ID != "5" {
		t.Fatalf("one invalid device among valid devices: %+v", got)
	}
	if audiosWithoutExclusive(`<domain><devices><audio id="1" type="pulseaudio" exclusive="maybe"></audio></devices></domain>`) != nil {
		t.Fatal("exclusive on another backend was marked")
	}
	if audiosWithoutExclusive(`<domain><devices><audio id="1" type="oss"><input exclusive="maybe"/></audio></devices></domain>`) != nil {
		t.Fatal("exclusive on input was marked")
	}
	if audiosWithoutExclusive(`<domain><devices><audio id="1" type="oss"><output><settings exclusive="maybe"/></output></audio></devices></domain>`) != nil {
		t.Fatal("exclusive on settings was marked")
	}
	if audiosWithoutExclusive("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if audiosWithoutExclusive("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingAudioExclusive(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingAudioExclusives": []missingAudioExclusive{{ID: "1"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudioexclusive", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明音频设备独占访问", "exclusive", "不改设备", "data-tip", "没有写明音频设备轮询开关", "1", "未写标识", "yes", "no"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"pulseaudio", "maybe", `exclusive="true"`} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an exclusive access switch via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingaudioexclusive", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些 OSS 音频设备已填写 exclusive") {
		t.Fatal("empty data rendered the missing notice: " + rendered.String())
	}
	if !strings.Contains(rendered.String(), "独占访问已写成 yes 或 no，没有填写 exclusive 的 OSS 音频设备，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}

func TestVMDetailRendersSectionNav(t *testing.T) {
	body, err := os.ReadFile("templates/vm_detail.html")
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	for _, want := range []string{
		`class="detail-nav"`, `href="#vm-power"`, `href="#vm-devices"`, `href="#vm-network"`, `href="#vm-snapshots"`,
		`href="#vm-checkpoints"`, `href="#vm-history"`, `href="#vm-xml"`,
		`id="vm-power"`, `id="vm-devices"`, `id="vm-network"`, `id="vm-snapshots"`,
		`id="vm-checkpoints"`, `id="vm-history"`, `id="vm-xml"`,
		"电源", "设备", "网络", "快照",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %s in section nav", want)
		}
	}
	navStart := strings.Index(text, `<nav class="detail-nav"`)
	navEnd := strings.Index(text[navStart:], `</nav>`)
	if navStart < 0 || navEnd < 0 {
		t.Fatal("section nav block missing")
	}
	nav := text[navStart : navStart+navEnd]
	for _, link := range []struct{ href, label string }{
		{"#vm-checkpoints", "增量备份检查点"},
		{"#vm-history", "资源趋势"},
		{"#vm-xml", "虚拟机 XML"},
	} {
		anchor := `<a href="` + link.href + `">` + link.label + `</a>`
		if !strings.Contains(nav, anchor) {
			t.Fatalf("section nav missing %s", anchor)
		}
		if !strings.Contains(text, `id="`+link.href[1:]+`"`) {
			t.Fatalf("section nav target missing %s", link.href)
		}
	}
}
