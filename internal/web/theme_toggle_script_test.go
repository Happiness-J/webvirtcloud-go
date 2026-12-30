package web

import (
	"os"
	"strings"
	"testing"
)

func TestThemeToggleLabelFollowsDocumentTheme(t *testing.T) {
	data, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	observer := strings.Index(script, "new MutationObserver(paintThemeFromDocument)")
	paint := strings.Index(script, "const paintTheme = () => {")
	if paint < 0 || observer < 0 || observer < paint {
		t.Fatal("theme label is painted only at load and click, so an external data-theme change leaves the button text stale")
	}
	if !strings.Contains(script, "attributeFilter: ['data-theme']") {
		t.Fatal("theme observer does not watch the document theme attribute")
	}
	if !strings.Contains(script, "themeToggle.textContent = dark ? '浅色' : '深色'") || !strings.Contains(script, "themeToggle.setAttribute('aria-pressed', dark ? 'true' : 'false')") {
		t.Fatal("theme button text and pressed state no longer share the current theme")
	}
}
