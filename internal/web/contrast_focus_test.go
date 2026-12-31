package web

import (
	"os"
	"strings"
	"testing"
)

func TestDarkBrandTextAndShellFocusContrast(t *testing.T) {
	data, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(data)
	dark := style[strings.Index(style, `:root[data-theme="dark"]`):]
	if !strings.Contains(dark, "--on-brand: #171A21;") || !strings.Contains(dark, "--on-brand-top: #171A21;") {
		t.Fatal("dark brand text or shell focus ring is missing")
	}
	light := style[:strings.Index(style, "@media (prefers-color-scheme: dark)")]
	for _, want := range []string{"--on-brand: #FFFFFF;", "--on-brand-top: #FFFFFF;"} {
		if !strings.Contains(light, want) {
			t.Fatalf("light theme missing %s", want)
		}
	}
	for _, want := range []string{
		".login-mark { width: 52px; height: 52px; display: grid; place-items: center; background: var(--sidebar); color: var(--sidebar-ink);",
		".job-center-count { min-width: 1.4em; padding: 0 6px; border-radius: 999px; background: var(--brand); color: var(--on-brand-top);",
		":root { --focus-shell: #E6E8EC; }",
		".sidebar a:focus-visible { outline: 3px solid var(--focus-shell); outline-color: var(--focus-shell); outline-offset: 2px; }",
		".theme-toggle:focus-visible, .density-toggle:focus-visible, .nav-toggle:focus-visible, .sidebar a:focus-visible {\n  outline: 2px solid var(--focus-shell);\n  outline-color: var(--focus-shell);",
	} {
		if !strings.Contains(style, want) {
			t.Fatalf("contrast rule missing %s", want)
		}
	}
}
