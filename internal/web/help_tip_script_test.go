package web

import (
	"os"
	"strings"
	"testing"
)

func TestHelpTipsCloseFromKeyboardAndOutside(t *testing.T) {
	data, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		"tip.tabIndex = 0",
		"event.key !== 'Escape'",
		"tip.blur()",
		"document.addEventListener('pointerdown'",
		"tip.contains(event.target)",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("help tips missing %s", want)
		}
	}
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	for _, want := range []string{
		"overflow-wrap:anywhere",
		"calc(100vw - 24px)",
		"@media (max-width: 640px)",
		"flex-wrap: wrap",
		"translateX(0)",
	} {
		if !strings.Contains(style, want) {
			t.Fatalf("help tip layout missing %s", want)
		}
	}
}
