package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestSoundsWithoutMultichannel(t *testing.T) {
	if soundsWithoutMultichannel(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without sound was marked")
	}
	if soundsWithoutMultichannel(`<domain><devices><sound model="ich9"></sound></devices></domain>`) {
		t.Fatal("omitted multichannel was marked")
	}
	if !soundsWithoutMultichannel(`<domain><devices><sound model="virtio" multichannel=""></sound></devices></domain>`) {
		t.Fatal("blank multichannel was not marked")
	}
	if !soundsWithoutMultichannel(`<domain><devices><sound model="ich6" multichannel="  "></sound></devices></domain>`) {
		t.Fatal("padded blank multichannel was not marked")
	}
	if !soundsWithoutMultichannel(`<domain><devices><sound model="ac97" multichannel="maybe"></sound></devices></domain>`) {
		t.Fatal("unknown multichannel was not marked")
	}
	for _, value := range []string{"yes", "no", " YES ", "No"} {
		if soundsWithoutMultichannel(`<domain><devices><sound model="virtio" multichannel="` + value + `"></sound></devices></domain>`) {
			t.Fatalf("multichannel %q was marked", value)
		}
	}
	if !soundsWithoutMultichannel(`<domain><devices><sound model="virtio" multichannel="yes"></sound><sound model="ich9" multichannel="other"></sound></devices></domain>`) {
		t.Fatal("a second sound with an invalid multichannel was not marked")
	}
	if soundsWithoutMultichannel("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if soundsWithoutMultichannel("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingSoundMultichannel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingSoundMultichannel": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundmultichannel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明声卡多通道", "multichannel", "yes", "no", "不改声卡", "data-tip", "声卡没有打开多通道"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingsoundmultichannel", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "多通道已写成 yes 或 no") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
