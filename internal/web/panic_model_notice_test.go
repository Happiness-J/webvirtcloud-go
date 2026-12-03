package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestPanicsWithoutModel(t *testing.T) {
	if panicsWithoutModel(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a panic device was marked")
	}
	if !panicsWithoutModel(`<domain><devices><panic></panic></devices></domain>`) {
		t.Fatal("panic without a model was not marked")
	}
	if !panicsWithoutModel(`<domain><devices><panic model="other"></panic></devices></domain>`) {
		t.Fatal("unknown model was not marked")
	}
	for _, model := range []string{"isa", "pseries", "hyperv", "s390", "pvpanic"} {
		if panicsWithoutModel(`<domain><devices><panic model="` + model + `"></panic></devices></domain>`) {
			t.Fatalf("%s was marked", model)
		}
	}
	if panicsWithoutModel(`<domain><features><vmcoreinfo state="on"/></features></domain>`) {
		t.Fatal("crash information without a panic device was marked")
	}
	if panicsWithoutModel("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if panicsWithoutModel("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingPanicModel(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingPanicModel": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpanicmodel", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明崩溃通知型号", "model", "pvpanic", "不改设备", "data-tip", "没有打开崩溃信息"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingpanicmodel", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有 panic") {
		t.Fatal("empty data rendered the missing notice")
	}
}
