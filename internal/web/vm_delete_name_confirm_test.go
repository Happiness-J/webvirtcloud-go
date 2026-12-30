package web

import (
	"os"
	"strings"
	"testing"
)

func TestVMDeleteRequiresExactNameBeforeEnable(t *testing.T) {
	page, err := os.ReadFile("templates/vm_detail.html")
	if err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	body := string(page)
	js := string(script)
	for _, want := range []string{
		`data-delete-name="{{.Data.VM}}"`,
		`data-delete-submit disabled`,
		`删除不可恢复`,
		`完全一致`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("delete form missing %s", want)
		}
	}
	for _, want := range []string{
		`button.disabled = input.value !== input.dataset.deleteName`,
		`event.key === 'Escape'`,
		`closeChangePreview(dialog)`,
		`data-preview-cancel`,
		`cancel.focus()`,
		`event.shiftKey && document.activeElement === first`,
	} {
		if !strings.Contains(js, want) {
			t.Fatalf("confirm script missing %s", want)
		}
	}
	if strings.Contains(js, "input.value.trim()") && strings.Contains(js, "deleteName") {
		t.Fatal("delete name match must not trim spaces")
	}
}
