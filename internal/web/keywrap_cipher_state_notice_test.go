package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidKeywrapCipherState(t *testing.T) {
	if invalidKeywrapCipherState(`<domain><keywrap><cipher name="aes" state="on"/></keywrap></domain>`) {
		t.Fatal("on")
	}
	if invalidKeywrapCipherState(`<domain><keywrap><cipher name="dea" state=" OFF "/></keywrap></domain>`) {
		t.Fatal("trimmed off")
	}
	if invalidKeywrapCipherState(`<domain><keywrap><cipher name=""/></keywrap></domain>`) {
		t.Fatal("omitted state")
	}
	if invalidKeywrapCipherState(`<domain><keywrap><cipher state="on"><foo state=""/></cipher></keywrap></domain>`) {
		t.Fatal("nested state")
	}
	if invalidKeywrapCipherState(`<domain></domain>`) {
		t.Fatal("omitted keywrap")
	}
	if invalidKeywrapCipherState(`<domain><keywrap></keywrap></domain>`) {
		t.Fatal("omitted cipher")
	}
	if invalidKeywrapCipherState(`<domain><keywrap><cipher name="des"/></keywrap></domain>`) {
		t.Fatal("cipher name is not state")
	}
	if !invalidKeywrapCipherState(`<domain><keywrap><cipher state=""/></keywrap></domain>`) {
		t.Fatal("empty state")
	}
	if !invalidKeywrapCipherState(`<domain><keywrap><cipher state="  "/></keywrap></domain>`) {
		t.Fatal("blank state")
	}
	if !invalidKeywrapCipherState(`<domain><keywrap><cipher state="maybe"/></keywrap></domain>`) {
		t.Fatal("unknown state")
	}
	if !invalidKeywrapCipherState(`<domain><keywrap><cipher state="on off"/></keywrap></domain>`) {
		t.Fatal("combined state")
	}
	if !invalidKeywrapCipherState(`<domain><keywrap><cipher state="aes"/></keywrap></domain>`) {
		t.Fatal("name value is not a state")
	}
	if invalidKeywrapCipherState(`<keywrap><cipher state=""/></keywrap><domain><keywrap><cipher state="on"/></keywrap></domain>`) {
		t.Fatal("keywrap outside domain")
	}
	if invalidKeywrapCipherState(`<domain><devices><keywrap><cipher state=""/></keywrap></devices></domain>`) {
		t.Fatal("keywrap not a direct child")
	}
	if invalidKeywrapCipherState("<not") {
		t.Fatal("unreadable xml")
	}
	if invalidKeywrapCipherState("  ") {
		t.Fatal("blank xml")
	}
}

func TestVMDetailRendersInvalidKeywrapCipherState(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidKeywrapCipherState": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidkeywrapcipherstate", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明密钥封装状态", "cipher", "不显示状态", "不改密钥封装", "data-tip", "没有写明密钥封装算法"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, `state="`) {
		t.Fatal("notice showed a cipher state as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidkeywrapcipherstate", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 state") && strings.Contains(rendered.String(), "但仍没有可用状态") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 cipher 元素、没有 state 属性，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
