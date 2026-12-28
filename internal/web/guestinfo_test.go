package web

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestClipGuestTextKeepsWholeRunes(t *testing.T) {
	short := "主机名 web-01"
	if got := clipGuestText(short, guestTextLimit); got != short {
		t.Fatalf("short text changed: %q", got)
	}
	// The cut lands inside the three-byte character 名.
	text := strings.Repeat("a", guestTextLimit-1) + "名"
	got := clipGuestText(text, guestTextLimit)
	if !utf8.ValidString(got) {
		t.Fatal("clipped guest text is not valid UTF-8")
	}
	if strings.Contains(got, "名") {
		t.Fatal("clip kept a character that starts past the limit")
	}
	if len(got) != guestTextLimit-1 {
		t.Fatalf("clipped length = %d, want %d", len(got), guestTextLimit-1)
	}
	exact := strings.Repeat("名", guestTextLimit/3)
	if got := clipGuestText(exact, guestTextLimit); got != exact {
		t.Fatalf("exact multibyte text changed: len %d -> %d", len(exact), len(got))
	}
}

func TestSanitizeGuestHostnameDropsPathAndExtraLines(t *testing.T) {
	if got := sanitizeGuestField("hostname", "web-01"); got != "web-01" {
		t.Fatalf("hostname = %q", got)
	}
	if got := sanitizeGuestField("hostname", "web-01\naccount=root path=/home/root"); got != "web-01" {
		t.Fatalf("extra hostname line kept: %q", got)
	}
	got := sanitizeGuestField("hostname", "/home/root")
	if strings.Contains(got, "/home/root") || strings.Contains(got, "root") {
		t.Fatalf("path hostname leaked: %q", got)
	}
	if got := sanitizeGuestField("os", "os.name : Example\nuser.0.name : root"); !strings.Contains(got, "user.0.name") {
		t.Fatal("os text should stay unchanged")
	}
}
