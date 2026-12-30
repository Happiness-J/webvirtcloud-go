package web

import (
	"os"
	"strings"
	"testing"
)

func TestAPIScopeBadgesFollowThemeTokens(t *testing.T) {
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	lightPaper := []string{
		".api-scope.read { color: #24527a; background: #e8f2fb; }",
		".api-scope.operate { color: #77510a; background: #fff2d8; }",
		".api-scope.admin { color: #9f2626; background: #fdeaea; }",
	}
	for _, rule := range lightPaper {
		if strings.Contains(style, rule) {
			t.Fatalf("api scope badge still paints a light-only fill: %s", rule)
		}
	}
	themed := []string{
		".api-scope.read { color: var(--focus); background: color-mix(in srgb, var(--focus) 16%, var(--panel)); }",
		".api-scope.operate { color: var(--warn); background: color-mix(in srgb, var(--warn) 16%, var(--panel)); }",
		".api-scope.admin { color: var(--bad); background: color-mix(in srgb, var(--bad) 14%, var(--panel)); }",
	}
	first := -1
	for _, rule := range themed {
		at := strings.Index(style, rule)
		if at < 0 {
			t.Fatalf("api scope badge missing theme token rule: %s", rule)
		}
		if first < 0 {
			first = at
		}
	}
	shell := strings.LastIndex(style, "/* 2026 visual system:")
	if shell < 0 || first > shell {
		t.Fatal("theme token rules must be declared before the shell so the shell can restate them")
	}
	tail := style[shell:]
	for _, rule := range themed {
		if !strings.Contains(tail, rule) {
			t.Fatalf("shell pass drops the theme token rule: %s", rule)
		}
	}
}
