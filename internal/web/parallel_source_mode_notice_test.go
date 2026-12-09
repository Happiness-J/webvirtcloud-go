package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestParallelsWithoutSourceMode(t *testing.T) {
	if parallelsWithoutSourceMode(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a parallel device was marked")
	}
	if parallelsWithoutSourceMode(`<domain><devices><parallel type="unix"></parallel></devices></domain>`) {
		t.Fatal("parallel without a source was marked")
	}
	if !parallelsWithoutSourceMode(`<domain><devices><parallel type="unix"><source></source></parallel></devices></domain>`) {
		t.Fatal("source without a mode was not marked")
	}
	if !parallelsWithoutSourceMode(`<domain><devices><parallel type="tcp"><source mode=""></source></parallel></devices></domain>`) {
		t.Fatal("blank mode was not marked")
	}
	if !parallelsWithoutSourceMode(`<domain><devices><parallel type="unix"><source mode="  "></source></parallel></devices></domain>`) {
		t.Fatal("padded blank mode was not marked")
	}
	if !parallelsWithoutSourceMode(`<domain><devices><parallel type="tcp"><source mode="client"></source></parallel></devices></domain>`) {
		t.Fatal("unknown mode was not marked")
	}
	for _, value := range []string{"bind", "connect", "server", " Connect "} {
		if parallelsWithoutSourceMode(`<domain><devices><parallel type="unix"><source mode="` + value + `"></source></parallel></devices></domain>`) {
			t.Fatalf("known mode %q was marked", value)
		}
	}
	if !parallelsWithoutSourceMode(`<domain><devices><parallel type="unix"><source mode="bind"></source></parallel><parallel type="tcp"><source mode="other"></source></parallel></devices></domain>`) {
		t.Fatal("a second parallel with an invalid mode was not marked")
	}
	if parallelsWithoutSourceMode("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if parallelsWithoutSourceMode("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingParallelSourceMode(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingParallelSourceMode": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingparallelsourcemode", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明并口来源模式", "mode", "bind", "server", "不改并口", "data-tip", "没有写明并口类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingparallelsourcemode", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "来源模式已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
