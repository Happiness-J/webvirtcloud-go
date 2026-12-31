package web

import (
	"os"
	"strings"
	"testing"
)

func TestOverviewButtonsMeetMobileTouchTarget(t *testing.T) {
	data, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(data)
	rule := "main .page-head .actions .btn, main .empty-state .btn { min-height: 44px; }"
	blockStart := strings.LastIndex(css, "@media (max-width: 720px) {")
	if blockStart < 0 {
		t.Fatal("narrow layout no longer has a 720px breakpoint")
	}
	if strings.Index(css, rule) < blockStart {
		t.Fatal("overview actions stay at the shared 34px button height on a phone")
	}
}
