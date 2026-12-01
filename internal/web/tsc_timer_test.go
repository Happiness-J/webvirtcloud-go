package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingTSCParavirt(t *testing.T) {
	got := missingTSCParavirt(`<domain><clock><timer name="tsc" mode="auto"/><timer name="kvmclock" present="yes"/></clock></domain>`)
	if got == nil || got.Name != "tsc" || got.Mode != "auto" {
		t.Fatalf("tsc mode auto was not marked: %#v", got)
	}
	got = missingTSCParavirt(`<domain><clock><timer name="hpet" present="no"/><timer name="pit" tickpolicy="delay"/><timer name="tsc"/></clock></domain>`)
	if got == nil || got.Mode != "" {
		t.Fatalf("tsc without mode was not marked: %#v", got)
	}
	got = missingTSCParavirt(`<domain><clock><timer name=" TSC " mode=" native "/></clock></domain>`)
	if got == nil || got.Name != "TSC" || got.Mode != "native" {
		t.Fatalf("padded tsc mode native was not marked: %#v", got)
	}
	got = missingTSCParavirt(`<domain><clock><timer name="tsc" mode=""/></clock></domain>`)
	if got == nil || got.Mode != "" {
		t.Fatalf("blank tsc mode was not marked: %#v", got)
	}
	if missingTSCParavirt(`<domain><clock><timer name="kvmclock" present="no"/><timer name="hpet" present="yes"/><timer name="pit" present="yes"/></clock></domain>`) != nil {
		t.Fatal("kvmclock hpet and pit without a tsc timer were marked")
	}
	if missingTSCParavirt(`<domain><clock></clock></domain>`) != nil {
		t.Fatal("empty clock was marked")
	}
	if missingTSCParavirt(`<domain></domain>`) != nil {
		t.Fatal("missing clock was marked")
	}
	if missingTSCParavirt(`<domain><clock><timer name="kvmclock" present="no"/><timer name="tsc" mode="paravirt"/></clock></domain>`) != nil {
		t.Fatal("tsc mode paravirt was marked despite kvmclock off")
	}
	if missingTSCParavirt(`<domain><clock><timer name="tsc" mode="PARAVIRT"/></clock></domain>`) != nil {
		t.Fatal("uppercase tsc mode paravirt was marked")
	}
	if missingTSCParavirt(`<domain><clock><timer name="tsc" mode=" paravirt "/></clock></domain>`) != nil {
		t.Fatal("padded tsc mode paravirt was marked")
	}
	if missingTSCParavirt("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if missingTSCParavirt("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingTSCParavirt(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingTSCParavirt": &tscTimerNotice{Name: "tsc", Mode: "auto"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtscparavirt", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"TSC 时钟没有半虚拟模式", "tsc", "paravirt", "不改计时器", "data-tip", "默认路径", "没有 kvmclock", "auto"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingtscparavirt", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "mode 已是 paravirt") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
