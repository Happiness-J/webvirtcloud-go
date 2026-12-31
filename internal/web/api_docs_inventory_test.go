package web

import (
	"os"
	"strings"
	"testing"
)

func TestAPIDocsPageListsEveryVersionedRoute(t *testing.T) {
	source, err := os.ReadFile("server.go")
	if err != nil {
		t.Fatal(err)
	}
	var routes []string
	for _, line := range strings.Split(string(source), "\n") {
		const marker = `mux.Handle("`
		start := strings.Index(line, marker)
		if start < 0 || !strings.Contains(line, "/api/v1/") {
			continue
		}
		rest := line[start+len(marker):]
		end := strings.Index(rest, `"`)
		if end < 0 {
			t.Fatalf("unclosed route: %s", line)
		}
		method, path, ok := strings.Cut(rest[:end], " ")
		if !ok || !strings.HasPrefix(path, "/api/v1/") {
			continue
		}
		routes = append(routes, method+" "+path)
	}
	if len(routes) < 8 {
		t.Fatalf("found %d versioned routes, want the inventory API", len(routes))
	}
	page, err := os.ReadFile("templates/api_docs.html")
	if err != nil {
		t.Fatal(err)
	}
	body := string(page)
	for _, route := range routes {
		_, path, _ := strings.Cut(route, " ")
		documented := path
		if strings.Contains(path, "/vms") {
			documented = strings.ReplaceAll(path, "{id}", "{hostID}")
		}
		if strings.Contains(path, "/jobs/") && !strings.HasSuffix(path, "/jobs/recent") {
			documented = strings.ReplaceAll(path, "{id}", "{jobID}")
		}
		if !strings.Contains(body, documented) {
			t.Errorf("docs page omits %s (looked for %s)", route, documented)
		}
	}
	for _, want := range []string{"/api/v1/webhooks", "/snapshots", "不会补发", ".Data.SpecVersion", "取消自启需要显式确认", "启用自启不需要确认"} {
		if !strings.Contains(body, want) {
			t.Errorf("docs page missing %s", want)
		}
	}
}

func TestAPIAutostartOffConfirmationMatchesDetail(t *testing.T) {
	spec, err := os.ReadFile("static/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	docs, err := os.ReadFile("templates/api_docs.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{string(spec), string(docs)} {
		if !strings.Contains(text, "autostart-off") && !strings.Contains(text, "取消自启") {
			t.Fatal("lifecycle docs omit turning autostart off")
		}
	}
	if !strings.Contains(string(spec), "Required for reboot, destroy, suspend, and autostart-off") {
		t.Fatal("OpenAPI no longer says autostart-off requires confirmation")
	}
	if !strings.Contains(string(spec), "Not required for start, shutdown, resume, or autostart-on") {
		t.Fatal("OpenAPI no longer says the other lifecycle actions stay unconfirmed")
	}
	off := false
	for _, action := range vmActions("operator", "running", "enable") {
		if action.Name != "autostart-off" {
			continue
		}
		off = action.Destructive && action.Confirm != ""
	}
	if !off {
		t.Fatal("detail button no longer requires confirmation for autostart-off")
	}
	selected := selectAPIVMAction("operator", "autostart-off", "running", "enable")
	if selected == nil || !selected.Destructive {
		t.Fatal("API no longer treats autostart-off as confirmed")
	}
	for _, action := range []string{"start", "shutdown", "resume", "autostart-on"} {
		selected = selectAPIVMAction("operator", action, "running", "disable")
		if action == "start" || action == "resume" {
			if selected != nil {
				t.Fatalf("%s was offered for a running VM", action)
			}
			continue
		}
		if selected == nil || selected.Destructive {
			t.Fatalf("%s confirmation changed: %#v", action, selected)
		}
	}
}

func TestOpenAPISpecMatchesRoutedPaths(t *testing.T) {
	source, err := os.ReadFile("server.go")
	if err != nil {
		t.Fatal(err)
	}
	spec, err := os.ReadFile("static/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	text := string(spec)
	latest := latestReleaseVersion(t)
	if !strings.Contains(text, "version: "+latest) {
		t.Fatalf("OpenAPI info.version = stale, want %s", latest)
	}
	for _, line := range strings.Split(string(source), "\n") {
		if !strings.Contains(line, `"/api/v1/`) {
			continue
		}
		start := strings.Index(line, `"`)
		end := strings.Index(line[start+1:], `"`)
		route := line[start+1 : start+1+end]
		method, path, ok := strings.Cut(route, " ")
		if !ok {
			continue
		}
		documented := strings.ReplaceAll(path, "{id}", "{hostID}")
		if !strings.Contains(text, documented+":") && !strings.Contains(text, documented+"\n") && !strings.Contains(text, " "+documented+":") {
			// Paths are YAML keys. The job id parameter name differs from the route.
			alt := strings.ReplaceAll(documented, "{id}", "{jobID}")
			if !strings.Contains(text, "  "+alt+":") && !strings.Contains(text, "  "+documented+":") {
				t.Errorf("openapi.yaml omits %s %s", method, path)
			}
		}
	}
	for _, want := range []string{
		"/api/v1/hosts:",
		"/api/v1/hosts/{hostID}/vms/{vm}/snapshots:",
		"/api/v1/jobs/{jobID}:",
		"/api/v1/resources:",
		"/api/v1/webhooks:",
		"created_at:",
		"pending is an in-process retry",
		"retry_href:",
		"A clone points at the new VM name",
		"Required for reboot, destroy, suspend, and autostart-off",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("openapi.yaml missing %s", want)
		}
	}
}

func latestReleaseVersion(t *testing.T) string {
	t.Helper()
	changelog, err := os.ReadFile("../../CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(changelog), "\n") {
		if !strings.HasPrefix(line, "## [") || strings.HasPrefix(line, "## [Unreleased]") {
			continue
		}
		version, _, ok := strings.Cut(strings.TrimPrefix(line, "## ["), "]")
		if !ok || version == "" {
			t.Fatalf("changelog heading %q has no version", line)
		}
		return version
	}
	t.Fatal("changelog has no released version")
	return ""
}
