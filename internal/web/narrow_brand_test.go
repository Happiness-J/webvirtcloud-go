package web

import (
	"os"
	"strings"
	"testing"
)

func TestNarrowTopbarBrandUsesEllipsis(t *testing.T) {
	data, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(data)
	marker := "@media (max-width: 960px)"
	start := strings.LastIndex(style, marker)
	if start < 0 {
		t.Fatal("missing narrow topbar media query")
	}
	block := style[start:]
	end := strings.Index(block, "\n}\n")
	if end < 0 {
		t.Fatal("missing end of narrow topbar media query")
	}
	block = block[:end]
	for _, want := range []string{
		"header.topbar .brand { flex: 1 1 auto; min-width: 0; max-width: 42%; overflow: hidden; text-overflow: ellipsis; }",
		"header.topbar .job-center-open { position: relative; z-index: 1; flex: 0 0 auto; }",
		"header.topbar .account { flex: 1 1 auto;",
		"header.topbar .account .badge { flex: 0 1 auto; min-width: 0; max-width: 4.5rem; overflow: hidden; text-overflow: ellipsis; }",
	} {
		if !strings.Contains(block, want) {
			t.Fatalf("narrow topbar missing %s", want)
		}
	}
	if strings.Contains(block, "header.topbar .account { flex: 0 0 auto;") {
		t.Fatal("narrow account still refuses to shrink")
	}
}

func TestNarrowTopbarHidesSecondaryControls(t *testing.T) {
	data, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(data)
	start := strings.LastIndex(style, "@media (max-width: 720px)")
	if start < 0 {
		t.Fatal("missing 720px media query")
	}
	block := style[start:]
	end := strings.Index(block, "\n}\n")
	if end < 0 {
		t.Fatal("missing end of 720px media query")
	}
	block = block[:end]
	want := "header.topbar .account .theme-toggle,\n  header.topbar .account .density-toggle,\n  header.topbar .account .badge { display: none; }"
	if !strings.Contains(block, want) {
		t.Fatal("390 topbar still shows theme, density, and role badge")
	}
}
