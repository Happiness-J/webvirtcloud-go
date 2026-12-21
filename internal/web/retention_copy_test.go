package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestJobsAndAuditPagesStateRetention(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	jobs := pageData{Title: "jobs", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Jobs": []store.Job{}, "Stats": store.QueueStats{}, "Page": 1,
	}}
	var rendered strings.Builder
	if err := templates["jobs"].ExecuteTemplate(&rendered, "base", jobs); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"WVC_JOB_RETENTION", "默认 30 天", "排队和运行中的任务不会被清理"} {
		if !strings.Contains(body, want) {
			t.Fatalf("jobs page missing %s", want)
		}
	}
	if !strings.Contains(body, "下一步") {
		t.Fatal("jobs page missing the failure next-step hint")
	}
	rendered.Reset()
	audit := pageData{Title: "audit", CSRF: "csrf", User: &store.User{Role: "admin"}, Data: auditPageData{ExportURL: "/audit/export"}}
	if err := templates["audit"].ExecuteTemplate(&rendered, "base", audit); err != nil {
		t.Fatal(err)
	}
	body = rendered.String()
	for _, want := range []string{"WVC_AUDIT_RETENTION", "默认 180 天", "哈希链锚点", "不能再导出"} {
		if !strings.Contains(body, want) {
			t.Fatalf("audit page missing %s", want)
		}
	}
}
