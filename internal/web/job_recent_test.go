package web

import (
	"os"
	"strings"
	"testing"
	"time"

	"webvirtcloud-go/internal/store"
)

func TestRecentJobItemKeepsScopeFieldsAndDuration(t *testing.T) {
	started := time.Date(2026, 12, 31, 1, 0, 0, 0, time.UTC)
	finished := started.Add(2*time.Minute + 3*time.Second)
	item := recentJobItemFrom(store.Job{
		ID: "job_123", HostName: "compute", Kind: "vm-action", Label: "web: start",
		Status: "failed", Error: "libvirt refused", CreatedAt: started, StartedAt: started, FinishedAt: finished,
	})
	if item.KindName != "虚拟机操作" || item.Target != "compute" || item.StatusName != "失败" {
		t.Fatalf("item labels = %#v", item)
	}
	if item.Href != "/jobs/job_123" || item.Elapsed != "2分3秒" || item.Created == "" || item.Error != "libvirt refused" {
		t.Fatalf("item links = %#v", item)
	}
	running := recentJobItemFrom(store.Job{ID: "job_run", Status: "running", StartedAt: time.Now().Add(-time.Minute)})
	if running.Elapsed == "" || running.Target != "未绑定主机（不会执行）" {
		t.Fatalf("running item = %#v", running)
	}
}

func TestRecentJobsCountActiveRows(t *testing.T) {
	jobs := []store.Job{
		{ID: "running", Status: "running"},
		{ID: "queued-new", Status: "queued"},
		{ID: "queued-old", Status: "queued"},
		{ID: "failed", Status: "failed"},
		{ID: "ok", Status: "succeeded"},
	}
	if countJobStatus(jobs, "running") != 1 || countJobStatus(jobs, "queued") != 2 {
		t.Fatal("active counts drifted")
	}
	active := countJobStatus(jobs, "running") + countJobStatus(jobs, "queued")
	if active != 3 {
		t.Fatalf("active = %d", active)
	}
}

func TestSignedInShellIncludesJobDrawer(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "错误", Nav: "", CSRF: "csrf", User: &store.User{Username: "viewer", Role: "viewer"}, Data: map[string]any{"Status": 404, "Message": "没有"}}
	var rendered strings.Builder
	if err := templates["error"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{
		`id="job-center-open"`, `aria-controls="job-center"`, `id="job-center"`,
		`data-job-recent="/api/v1/jobs/recent"`, `href="/jobs"`, "查看全部", "任务中心",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("shell missing %s", want)
		}
	}
}

func TestJobDrawerKeyboardMovesBetweenTasks(t *testing.T) {
	script, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	body := string(script)
	for _, want := range []string{
		"const jobItems = () => Array.from(jobCenter.querySelectorAll('.job-drawer-list a, .job-drawer-foot a'));",
		"if (event.key !== 'ArrowDown' || event.altKey || event.metaKey || event.ctrlKey) return;",
		"if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;",
		"items[next].focus();",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("job drawer keyboard missing %s", want)
		}
	}
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	if !strings.Contains(style, ".job-drawer { position: fixed; inset: 0; z-index: 45; width: 100%; }") {
		t.Fatal("job drawer must stay fixed to the viewport so its footer is reachable")
	}
	if !strings.Contains(style, "position: fixed;\n    left: 0; right: 0; bottom: 0;") {
		t.Fatal("mobile bottom navigation must stay fixed to the viewport")
	}
	if !strings.Contains(style, ".job-drawer-panel { bottom: calc(64px + env(safe-area-inset-bottom)); }") {
		t.Fatal("job drawer must clear the mobile bottom navigation")
	}
}
