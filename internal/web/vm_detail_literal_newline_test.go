package web

import (
	"strings"
	"testing"
)

func TestVMDetailTemplateCallsHaveNoLiteralNewline(t *testing.T) {
	source, err := templateFS.ReadFile("templates/vm_detail.html")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(source), `\n{{template`) {
		t.Fatal("vm detail still escapes a newline before a template call")
	}
}
