package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVMDetailCloneButtonFollowsPowerState(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	for _, state := range []string{"running", "paused"} {
		page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
			"Host":   map[string]any{"ID": "host"},
			"VM":     "guest",
			"Detail": map[string]any{"Domain": map[string]any{"State": state}},
		}}
		var rendered strings.Builder
		if err := templates["vm_detail"].ExecuteTemplate(&rendered, "vmcloneform", page); err != nil {
			t.Fatal(err)
		}
		body := rendered.String()
		if !strings.Contains(body, `data-confirm="完整克隆会复制整块磁盘，继续吗？" disabled>克隆</button>`) {
			t.Fatalf("%s clone button stayed enabled", state)
		}
		if !strings.Contains(body, "请先关机，再填写新名称并克隆。") {
			t.Fatalf("%s clone hint missing", state)
		}
	}
	off := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Host":   map[string]any{"ID": "host"},
		"VM":     "guest",
		"Detail": map[string]any{"Domain": map[string]any{"State": "shut off"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "vmcloneform", off); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if strings.Contains(body, "请先关机，再填写新名称并克隆。") {
		t.Fatal("shut off guest still showed the running clone hint")
	}
	if !strings.Contains(body, `data-confirm="完整克隆会复制整块磁盘，继续吗？">克隆</button>`) {
		t.Fatal("shut off clone button was not enabled")
	}
	if strings.Contains(body, `name="linked"`) || strings.Contains(body, "qcow2 backing file") {
		t.Fatal("clone form still offered a linked clone")
	}
	if !strings.Contains(body, "这里只做完整复制") {
		t.Fatal("full copy limitation was not shown")
	}
}
