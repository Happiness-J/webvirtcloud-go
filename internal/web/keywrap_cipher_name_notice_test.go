package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidKeywrapCipherName(t *testing.T) {
	if invalidKeywrapCipherName(`<domain><keywrap><cipher name="aes" state="on"/></keywrap></domain>`) {
		t.Fatal("aes")
	}
	if invalidKeywrapCipherName(`<domain><keywrap><cipher name=" DEA " state="off"/></keywrap></domain>`) {
		t.Fatal("trimmed mixed case")
	}
	if invalidKeywrapCipherName(`<domain><keywrap><cipher state="on"/></keywrap></domain>`) {
		t.Fatal("omitted name")
	}
	if invalidKeywrapCipherName(`<domain><keywrap><cipher name="aes"><foo name=""/></cipher></keywrap></domain>`) {
		t.Fatal("nested name")
	}
	if invalidKeywrapCipherName(`<domain></domain>`) {
		t.Fatal("omitted keywrap")
	}
	if invalidKeywrapCipherName(`<domain><keywrap></keywrap></domain>`) {
		t.Fatal("omitted cipher")
	}
	if invalidKeywrapCipherName(`<domain><pm><suspend-to-disk enabled=""/></pm></domain>`) {
		t.Fatal("suspend to disk is not keywrap")
	}
	if !invalidKeywrapCipherName(`<domain><keywrap><cipher name=""/></keywrap></domain>`) {
		t.Fatal("empty name")
	}
	if !invalidKeywrapCipherName(`<domain><keywrap><cipher name="  "/></keywrap></domain>`) {
		t.Fatal("blank name")
	}
	if !invalidKeywrapCipherName(`<domain><keywrap><cipher name="des"/></keywrap></domain>`) {
		t.Fatal("other value")
	}
	if !invalidKeywrapCipherName(`<domain><keywrap><cipher name="aes dea"/></keywrap></domain>`) {
		t.Fatal("both words")
	}
	if !invalidKeywrapCipherName(`<domain><keywrap><cipher name="on"/></keywrap></domain>`) {
		t.Fatal("state is not a name")
	}
	if invalidKeywrapCipherName(`<keywrap><cipher name=""/></keywrap><domain><keywrap><cipher name="aes"/></keywrap></domain>`) {
		t.Fatal("keywrap outside domain")
	}
	if invalidKeywrapCipherName(`<domain><devices><keywrap><cipher name=""/></keywrap></devices></domain>`) {
		t.Fatal("keywrap not a direct child")
	}
	if invalidKeywrapCipherName("<not") {
		t.Fatal("unreadable")
	}
	if invalidKeywrapCipherName("  ") {
		t.Fatal("blank document")
	}
}

func TestVMDetailRendersInvalidKeywrapCipherName(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidKeywrapCipherName": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidkeywrapciphername", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明密钥封装算法", "cipher", "不显示算法", "不改密钥封装", "data-tip", "没有写明挂起到磁盘"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, `name="`) {
		t.Fatal("notice showed a cipher name as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidkeywrapciphername", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 name") && strings.Contains(rendered.String(), "但仍没有可用算法") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 cipher 元素、没有 name 属性，或这台虚拟机的定义读不到。") {
		t.Fatal("empty state missing")
	}
}
