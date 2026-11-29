package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestEmulatedSoundModelSkipsVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<sound model="ich9"/>
		<sound model="virtio"/>
		<sound model="ac97"/>
	</devices></domain>`
	got := emulatedSoundModel(xmlText)
	if len(got) != 2 || got[0].Model != "ich9" || got[1].Model != "ac97" {
		t.Fatalf("emulated sound = %#v", got)
	}
	if emulatedSoundModel(`<domain><devices><sound model="virtio"/></devices></domain>`) != nil {
		t.Fatal("virtio sound was marked")
	}
	if emulatedSoundModel(`<domain><devices><sound model=""/></devices></domain>`) != nil {
		t.Fatal("empty model was marked")
	}
	if emulatedSoundModel(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("missing sound was marked")
	}
	if emulatedSoundModel("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if emulatedSoundModel("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersEmulatedSound(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"EmulatedSound": []emulatedSound{{Model: "ich6"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "emulatedsound", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"模拟声卡", "ich6", "不改声卡", "推荐 virtio"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "emulatedsound", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "声卡已是 virtio") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
