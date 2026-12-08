package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestParallelsWithoutTarget(t *testing.T) {
	if parallelsWithoutTarget(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a parallel device was marked")
	}
	if parallelsWithoutTarget(`<domain><devices><parallel type="pty"></parallel></devices></domain>`) {
		t.Fatal("omitted port was marked")
	}
	if parallelsWithoutTarget(`<domain><devices><parallel type="file"><target port="0"></target></parallel></devices></domain>`) {
		t.Fatal("port zero was marked")
	}
	if !parallelsWithoutTarget(`<domain><devices><parallel type="tcp"><target port="  "></target></parallel></devices></domain>`) {
		t.Fatal("blank port was not marked")
	}
	if !parallelsWithoutTarget(`<domain><devices><parallel type="unix"><target port=""></target></parallel></devices></domain>`) {
		t.Fatal("empty port was not marked")
	}
	if !parallelsWithoutTarget(`<domain><devices><parallel type="dev"><target port="other"></target></parallel></devices></domain>`) {
		t.Fatal("non-numeric port was not marked")
	}
	if !parallelsWithoutTarget(`<domain><devices><parallel type="pty"><target port="-1"></target></parallel></devices></domain>`) {
		t.Fatal("negative port was not marked")
	}
	if parallelsWithoutTarget(`<domain><devices><parallel type="pty"><target port="1"></target></parallel><parallel type="file"><target port="0"></target></parallel></devices></domain>`) {
		t.Fatal("known ports were marked")
	}
	if !parallelsWithoutTarget(`<domain><devices><parallel type="pty"><target port="0"></target></parallel><parallel type="file"><target port=" "></target></parallel></devices></domain>`) {
		t.Fatal("one blank port among known ports was not marked")
	}
	if parallelsWithoutTarget(`<domain><devices><parallel><target port="1"></target></parallel></devices></domain>`) {
		t.Fatal("known port without a type was marked")
	}
	if parallelsWithoutTarget("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if parallelsWithoutTarget("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingParallelTarget(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingParallelTarget": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingparalleltarget", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明并口目标", "port", "不改并口", "data-tip", "没有写明并口类型"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingparalleltarget", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有并口，但 target port") {
		t.Fatal("empty data rendered the missing notice")
	}
}
