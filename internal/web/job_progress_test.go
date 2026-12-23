package web

import (
	"strings"
	"testing"
	"time"

	"webvirtcloud-go/internal/store"
)

func TestJobElapsedTextUsesTheRealStart(t *testing.T) {
	now := time.Now()
	running := store.Job{Status: "running", StartedAt: now.Add(-2*time.Minute - 5*time.Second)}
	got := jobElapsedText(running)
	if !strings.HasPrefix(got, "2分") {
		t.Fatalf("elapsed = %q, want about 2 minutes", got)
	}
	if strings.Contains(got, "%") {
		t.Fatalf("elapsed invented a percentage: %q", got)
	}
	if jobElapsedText(store.Job{Status: "running"}) != "" {
		t.Fatal("missing start time produced a duration")
	}
	if jobElapsedText(store.Job{Status: "succeeded", StartedAt: now.Add(-time.Hour)}) != "" {
		t.Fatal("finished job still reported a running duration")
	}
}

func TestJobDetailShowsRunningStageWithoutAPercentage(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "job", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Job": store.Job{
			ID: "job-1", Status: "running", Label: "克隆 web", Tool: "virt-clone",
			StartedAt: time.Now().Add(-90 * time.Second), Progress: "正在完整复制磁盘",
		},
		"CommandLine": "virt-clone --original web --name web-2 --auto-clone",
	}}
	var rendered strings.Builder
	if err := templates["job_detail"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"已运行", "正在完整复制磁盘", "不显示百分比", "正在执行"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s\n%s", want, body)
		}
	}
	if strings.Contains(body, "%") && strings.Contains(body, "进度") {
		t.Fatal(body)
	}
}

func TestJobsListShowsRunningElapsed(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "jobs", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Page": 1,
		"Jobs": []store.Job{{
			ID: "job-1", Status: "running", Label: "克隆 web", Tool: "virt-clone", UserName: "ops",
			StartedAt: time.Now().Add(-3 * time.Minute), Progress: "正在完整复制磁盘", CreatedAt: time.Now(),
		}},
	}}
	var rendered strings.Builder
	if err := templates["jobs"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"已运行", "正在完整复制磁盘"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s\n%s", want, body)
		}
	}
}
