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
	if !strings.Contains(light, "--focus: #4450B0;") {
		t.Fatal("light focus color is below 4.5:1 on the page background")
	}
	for _, want := range []string{"--on-brand: #FFFFFF;", "--on-brand-top: #FFFFFF;"} {
		if !strings.Contains(light, want) {
			t.Fatalf("light theme missing %s", want)
		}
	}
	for _, want := range []string{
		".login-mark { width: 52px; height: 52px; display: grid; place-items: center; background: var(--sidebar); color: var(--sidebar-ink);",
		".job-center-count { min-width: 1.4em; padding: 0 6px; border-radius: 999px; background: var(--brand); color: var(--on-brand-top);",
		":root { --focus-shell: #E6E8EC; }",
		".sidebar a:focus-visible { outline: 3px solid var(--focus-shell); outline-offset: 2px; }",
		".sidebar a:focus-visible { outline-color: var(--focus-shell); }",
		".brand span { color: var(--topbar-ink); }",
	} {
		if !strings.Contains(style, want) {
			t.Fatalf("contrast rule missing %s", want)
		}
	}
}
