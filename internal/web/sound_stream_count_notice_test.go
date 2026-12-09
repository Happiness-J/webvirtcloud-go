package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundsWithoutStreamCount(t *testing.T) {
	if soundsWithoutStreamCount(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without sound was marked")
	}
	if soundsWithoutStreamCount(`<domain><devices><sound model="ich9"></sound></devices></domain>`) {
		t.Fatal("sound without streams was marked")
	}
	if !soundsWithoutStreamCount(`<domain><devices><sound model="virtio" streams=""></sound></devices></domain>`) {
		t.Fatal("blank streams was not marked")
	}
	if !soundsWithoutStreamCount(`<domain><devices><sound model="ich6" streams="  "></sound></devices></domain>`) {
		t.Fatal("padded blank streams was not marked")
	}
	for _, value := range []string{"0", "-1", "1.5", "two"} {
		if !soundsWithoutStreamCount(`<domain><devices><sound model="ac97" streams="` + value + `"></sound></devices></domain>`) {
			t.Fatalf("streams %q was not marked", value)
		}
	}
	for _, value := range []string{"1", "2", " 4 "} {
		if soundsWithoutStreamCount(`<domain><devices><sound model="ich9" streams="` + value + `"></sound></devices></domain>`) {
			t.Fatalf("positive streams %q was marked", value)
		}
	}
	if !soundsWithoutStreamCount(`<domain><devices><sound model="virtio" streams="2"></sound><sound model="ich9" streams="0"></sound></devices></domain>`) {
		t.Fatal("a second sound with an invalid stream count was not marked")
	}
	if soundsWithoutStreamCount("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if soundsWithoutStreamCount("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingSoundStreamCount(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSoundStreamCount": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundstreamcount", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明声卡音频流数量", "streams", "正整数", "不改声卡", "data-tip", "声卡没有打开多通道"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundstreamcount", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "音频流数量已是正整数") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
