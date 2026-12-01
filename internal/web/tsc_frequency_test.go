package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingTSCFrequency(t *testing.T) {
	got := missingTSCFrequency(`<domain><clock><timer name="tsc" mode="paravirt"/><timer name="kvmclock" present="yes"/></clock></domain>`)
	if got == nil || got.Name != "tsc" {
		t.Fatalf("tsc without frequency was not marked: %#v", got)
	}
	got = missingTSCFrequency(`<domain><clock><timer name="hpet" present="no"/><timer name="pit" tickpolicy="delay"/><timer name="tsc" mode="auto"/></clock></domain>`)
	if got == nil || got.Name != "tsc" {
		t.Fatalf("tsc mode auto without frequency was not marked: %#v", got)
	}
	got = missingTSCFrequency(`<domain><clock><timer name=" TSC " frequency=" "/></clock></domain>`)
	if got == nil || got.Name != "TSC" {
		t.Fatalf("blank padded frequency was not marked: %#v", got)
	}
	got = missingTSCFrequency(`<domain><clock><timer name="tsc" frequency=""/></clock></domain>`)
	if got == nil || got.Name != "tsc" {
		t.Fatalf("empty frequency was not marked: %#v", got)
	}
	if missingTSCFrequency(`<domain><clock><timer name="kvmclock" present="no"/><timer name="hpet" present="yes"/><timer name="pit" present="yes"/></clock></domain>`) != nil {
		t.Fatal("kvmclock hpet and pit without a tsc timer were marked")
	}
	if missingTSCFrequency(`<domain><clock></clock></domain>`) != nil {
		t.Fatal("empty clock was marked")
	}
	if missingTSCFrequency(`<domain></domain>`) != nil {
		t.Fatal("missing clock was marked")
	}
	if missingTSCFrequency(`<domain><clock><timer name="tsc" mode="native" frequency="3000000000"/></clock></domain>`) != nil {
		t.Fatal("tsc with a numeric frequency was marked despite native mode")
	}
	if missingTSCFrequency(`<domain><clock><timer name="tsc" mode="paravirt" frequency=" 2500000000 "/></clock></domain>`) != nil {
		t.Fatal("padded tsc frequency was marked")
	}
	if missingTSCFrequency("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if missingTSCFrequency("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingTSCFrequency(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTSCFrequency": &tscFrequencyNotice{Name: "tsc"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtscfrequency", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"TSC 时钟没有写明频率", "tsc", "frequency", "不改计时器", "data-tip", "默认频率", "没有半虚拟模式"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtscfrequency", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已填写 frequency") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
