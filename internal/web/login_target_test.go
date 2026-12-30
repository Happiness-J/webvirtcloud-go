package web

import (
	"os"
	"strings"
	"testing"
)

func TestLoginPrimaryButtonMeetsTouchTarget(t *testing.T) {
	data, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(data)
	rule := ".login-card .btn.primary { min-height: 44px; }"
	if !strings.Contains(css, rule) {
		t.Fatal("login primary button is below a 44px touch target")
	}
	if strings.Index(css, rule) < strings.LastIndex(css, ".btn {\n") {
		t.Fatal("login touch target is overridden by the shared button rule")
	}
}
