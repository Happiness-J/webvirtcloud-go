package web

import (
	"os"
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestListenPortFollowsConfiguredAddress(t *testing.T) {
	for _, item := range []struct{ addr, want string }{
		{"0.0.0.0:9090", "9090"},
		{"[::]:9443", "9443"},
		{"127.0.0.1:8080", "8080"},
		{":8080", "8080"},
	} {
		if got := listenPort(item.addr); got != item.want {
			t.Fatalf("listenPort(%q) = %q, want %q", item.addr, got, item.want)
		}
	}
	for _, addr := range []string{"", "panel", "0.0.0.0:http", "0.0.0.0:0", "0.0.0.0:65536"} {
		if got := listenPort(addr); got != "" {
			t.Fatalf("listenPort(%q) = %q, want empty", addr, got)
		}
	}
	if got := metricsScrapeTarget("0.0.0.0:9090"); got != "panel:9090" {
		t.Fatalf("scrape target = %q", got)
	}
	if got := metricsScrapeTarget("not-an-address"); got != "panel:8080" {
		t.Fatalf("fallback scrape target = %q", got)
	}
	if got := listenPort("127.0.0.1:08080"); got != "8080" {
		t.Fatalf("listenPort leading zeros = %q", got)
	}
	if got := exampleBaseURL("0.0.0.0:09090"); got != "http://127.0.0.1:9090" {
		t.Fatalf("example base = %q", got)
	}
	if got := exampleBaseURL("not-an-address"); got != "http://127.0.0.1:8080" {
		t.Fatalf("fallback example base = %q", got)
	}
}

func TestMonitoringExampleUsesListenPort(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "监控对接", CSRF: "csrf", User: &store.User{Role: "viewer"}, Data: map[string]any{
		"Host": store.Host{ID: "host-1", Name: "compute"}, "Enabled": true, "MetricsTarget": "panel:9090",
	}}
	var rendered strings.Builder
	if err := templates["monitoring"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, `targets: ["panel:9090"]`) || strings.Contains(body, "panel:8080") {
		t.Fatalf("monitoring example keeps the default port: %s", body)
	}
}

func TestAPIDocsExampleUsesListenPort(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "OpenAPI", CSRF: "csrf", User: &store.User{Role: "viewer"}, Data: map[string]any{
		"ExampleBaseURL": "http://127.0.0.1:9090",
	}}
	var rendered strings.Builder
	if err := templates["api_docs"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, `export WVC_BASE_URL="http://127.0.0.1:9090"`) || strings.Contains(body, "127.0.0.1:8080") {
		t.Fatalf("API example keeps the default port: %s", body)
	}
}

func TestConsoleHintsUseCurrentPort(t *testing.T) {
	for _, path := range []string{"static/console.js", "static/spice.js"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		script := string(data)
		if strings.Contains(script, "localhost:8080") {
			t.Fatalf("%s still tells the operator to use port 8080", path)
		}
		if !strings.Contains(script, "window.location.port") {
			t.Fatalf("%s does not follow the page port", path)
		}
	}
}
