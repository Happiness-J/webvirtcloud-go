package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundsWithoutAlias(t *testing.T) {
	if soundsWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a sound device was marked")
	}
	if soundsWithoutAlias(`<domain><devices><sound model="ich9"><address type="pci"></address></sound></devices></domain>`) != nil {
		t.Fatal("omitted alias was marked")
	}
	for _, value := range []string{"sound0", "ua-sound", "sound.0", "sound_1"} {
		if soundsWithoutAlias(`<domain><devices><sound model="ich9"><alias name="`+value+`"></alias></sound></devices></domain>`) != nil {
			t.Fatalf("usable alias %q was marked", value)
		}
	}
	blank := soundsWithoutAlias(`<domain><devices><sound model="ich9"><alias name=""></alias></sound></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "ich9" {
		t.Fatalf("blank alias = %+v", blank)
	}
	missingName := soundsWithoutAlias(`<domain><devices><sound model="ac97"><alias></alias></sound></devices></domain>`)
	if len(missingName) != 1 || missingName[0].Model != "ac97" {
		t.Fatalf("missing alias name = %+v", missingName)
	}
	padded := soundsWithoutAlias(`<domain><devices><sound model="ich9"><alias name=" sound0 "></alias></sound></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "ich9" {
		t.Fatalf("padded alias = %+v", padded)
	}
	spaced := soundsWithoutAlias(`<domain><devices><sound model="ich9"><alias name="sound 0"></alias></sound></devices></domain>`)
	if len(spaced) != 1 || spaced[0].Model != "ich9" {
		t.Fatalf("spaced alias = %+v", spaced)
	}
	slash := soundsWithoutAlias(`<domain><devices><sound model="ich9"><alias name="sound/0"></alias></sound></devices></domain>`)
	if len(slash) != 1 || slash[0].Model != "ich9" {
		t.Fatalf("slash alias = %+v", slash)
	}
	unnamed := soundsWithoutAlias(`<domain><devices><sound><alias name=""></alias></sound></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed sound = %+v", unnamed)
	}
	mixed := soundsWithoutAlias(`<domain><devices><sound model="ich9"><alias name="sound0"></alias></sound><sound model="ac97"><alias name=""></alias></sound><sound model="virtio"></sound></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "ac97" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if soundsWithoutAlias(`<domain><devices><sound model="ich9"><driver iommu="on"></driver></sound></devices></domain>`) != nil {
		t.Fatal("model or driver was treated as an alias")
	}
	if soundsWithoutAlias(`<domain><devices><sound model="ich9"><codec type="duplex"><alias name=""></alias></codec></sound></devices></domain>`) != nil {
		t.Fatal("nested alias was treated as the sound alias")
	}
	if soundsWithoutAlias(`<domain><devices><memballoon model="virtio"><alias name=""></alias></memballoon></devices></domain>`) != nil {
		t.Fatal("balloon was marked as a sound device")
	}
	if soundsWithoutAlias(`<domain><sound model="ich9"><alias name=""></alias></sound></domain>`) != nil {
		t.Fatal("sound outside devices was marked")
	}
	if soundsWithoutAlias("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if soundsWithoutAlias("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingSoundAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSoundAliases": []missingSoundAlias{{Model: "ich9"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundalias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明声卡别名", "alias", "不改声卡", "data-tip", "没有写明声卡型号", "ich9", "未写型号", "不显示别名"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"ua-secret", "sound/0", "name=\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an alias via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundalias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些声卡已填写 alias") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "声卡别名已由字母、数字、下划线、连字符或点组成，没有填写 alias，没有声卡，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
