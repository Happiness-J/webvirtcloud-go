package web

import (
	"os"
	"strings"
	"testing"
)

func TestEmptyAndErrorStatesKeepReadableLayout(t *testing.T) {
	cssBytes, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(cssBytes)
	root := css[:strings.Index(css, ".login-wrap{background:var(--bg)}")]
	for _, token := range []string{"--space-2: 8px", "--space-4: 16px"} {
		if !strings.Contains(root, token) {
			t.Fatalf("spacing token %s is not declared for the page", token)
		}
	}
	if strings.Contains(root, "--space-2:8px") {
		t.Fatalf("spacing tokens are still inside a rule that does not apply to the page")
	}
	emptyRule := css[strings.Index(css, ".empty-state{display:grid"):]
	emptyRule = emptyRule[:strings.Index(emptyRule, "\n")]
	if !strings.Contains(emptyRule, "gap:8px") {
		t.Fatalf("empty state title and copy have no gap: %s", emptyRule)
	}
	for _, want := range []string{
		`.monitor-alerts[data-state="error"]`,
		`.job-drawer-empty[data-state="error"]`,
		`.empty-state-error`,
	} {
		if !strings.Contains(css, want) {
			t.Fatalf("error state layout missing %s", want)
		}
	}

	monitor, err := os.ReadFile("static/monitoring.js")
	if err != nil {
		t.Fatal(err)
	}
	app, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	base, err := os.ReadFile("templates/base.html")
	if err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile("templates/monitoring.html")
	if err != nil {
		t.Fatal(err)
	}
	body := string(monitor) + string(app) + string(base) + string(page)
	for _, want := range []string{
		`dataset.state = "empty"`,
		`dataset.state = "alert"`,
		`dataset.state = "error"`,
		`data-state="empty"`,
		`无告警`,
		`告警暂时不可用`,
		`还没有任务。创建或操作虚拟机后，进度会显示在这里。`,
		`最近任务暂时不可用。打开任务队列查看全部。`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("empty or error copy missing %s", want)
		}
	}
}
