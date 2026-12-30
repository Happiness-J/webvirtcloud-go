package web

import (
	"os"
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestClassifyFailureUsesStoredTextOnly(t *testing.T) {
	cases := map[string]string{
		"虚拟机名称无效":                            "name",
		"storage pool not found":             "notfound",
		"no space left on device":            "storage",
		"解密主机连接信息失败，详情见服务端日志":                "connect",
		"permission denied":                  "permission",
		"context deadline exceeded: timeout": "timeout",
		"domain already exists":              "conflict",
		"something unexpected":               "other",
		"":                                   "other",
	}
	for text, want := range cases {
		if got := classifyFailure(text); got != want {
			t.Fatalf("%q -> %s, want %s", text, got, want)
		}
	}
}

func TestFailureGroupsCountAndClip(t *testing.T) {
	long := strings.Repeat("名称无效 ", 40)
	jobs := []store.Job{
		{ID: "a", Status: "failed", Label: "创建", Error: "虚拟机名称无效"},
		{ID: "b", Status: "failed", Label: "创建", Error: long},
		{ID: "c", Status: "succeeded", Label: "开机", Error: ""},
		{ID: "d", Status: "failed", Label: "隐藏", Error: ""},
	}
	groups := failureGroups(jobs)
	if len(groups) != 2 || groups[0].Key != "name" || groups[0].Count != 2 || len(groups[0].Examples) != 2 {
		t.Fatalf("groups = %#v", groups)
	}
	if got := []rune(groups[0].Examples[1].Error); len(got) != 161 {
		t.Fatalf("clipped length %d", len(got))
	}
	if groups[1].Key != "other" || groups[1].Examples[0].Error != "失败原因未记录" {
		t.Fatalf("hidden group = %#v", groups[1])
	}
	hidden := failureGroups([]store.Job{{ID: "s", Status: "failed", Sensitive: true, Error: "secret token"}})
	if len(hidden) != 1 || hidden[0].Key != "other" || hidden[0].Examples[0].Error != "失败原因已隐藏" {
		t.Fatalf("sensitive group = %#v", hidden)
	}
}

func TestFailureGroupsKeepRecordedReason(t *testing.T) {
	jobs := []store.Job{{
		ID: "job-q-1", Status: "failed", Label: "快照 queue-04",
		Error: `任务类型与工具组合不合法: 未知任务类型 "vm"`,
	}}
	groups := failureGroups(jobs)
	if len(groups) != 1 || groups[0].Count != 1 || len(groups[0].Examples) != 1 {
		t.Fatalf("groups = %#v", groups)
	}
	got := groups[0].Examples[0].Error
	if got == "失败原因已隐藏或未记录" || !strings.Contains(got, "未知任务类型") {
		t.Fatalf("recorded failure was replaced: %q", got)
	}
}

func TestJobRetryPointsBackWithoutResubmitting(t *testing.T) {
	failed := store.Job{
		Status: "failed", HostID: "host-1", Kind: "vm-action", Tool: "virsh",
		ArgsJSON: `["start","web"]`,
	}
	got := jobRetry(failed, "operator")
	if got.Href != "/hosts/host-1/vms/web" || got.Label == "" {
		t.Fatalf("retry = %#v", got)
	}
	if got := jobRetry(failed, "viewer"); got.Href != "" {
		t.Fatalf("viewer retry = %#v", got)
	}
	failed.Sensitive = true
	if got := jobRetry(failed, "admin"); got.Href != "" {
		t.Fatalf("sensitive retry = %#v", got)
	}
	commandJob := store.Job{Status: "failed", HostID: "host-1", Kind: "command", Tool: "virsh", ArgsJSON: `["start","web"]`}
	if got := jobRetry(commandJob, "admin"); got.Href != "" {
		t.Fatalf("free-form command offered a retry: %#v", got)
	}
	cloneJob := store.Job{Status: "failed", HostID: "host-1", Kind: "vm-clone", Tool: "virt-clone", ArgsJSON: `["--original","web prod","--name","web copy","--auto-clone"]`}
	got = jobRetry(cloneJob, "operator")
	if got.Href != "/hosts/host-1/vms/web%20copy" {
		t.Fatalf("clone retry pointed at the source or a bad name: %#v", got)
	}
	cloneJob.ArgsJSON = `["--original","web prod","--auto-clone"]`
	if got := jobRetry(cloneJob, "operator"); got.Href != "" {
		t.Fatalf("clone retry without a target: %#v", got)
	}
}

func TestJobDetailRendersRetryWithoutAReplayButton(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "job", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Job":         store.Job{ID: "job-1", Status: "failed", Label: "web: start", Tool: "virsh", Error: "没有找到这台虚拟机"},
		"CommandLine": "virsh start web",
		"Retry":       jobRetryTarget{Href: "/hosts/host-1/vms/web", Label: "返回虚拟机重新操作"},
	}}
	var rendered strings.Builder
	if err := templates["job_detail"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有找到这台虚拟机", "不会自动重做", `href="/hosts/host-1/vms/web"`, "返回虚拟机重新操作"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s\n%s", want, body)
		}
	}
	if strings.Contains(body, "重新执行") || strings.Contains(body, "/retry") {
		t.Fatal("detail offered to replay the failed job")
	}
}

func TestSafeJobRetryHrefRejectsExternalLinks(t *testing.T) {
	if !safeJobRetryHref("/hosts/host-1/vms/bad%20name") {
		t.Fatal("local VM page was rejected")
	}
	for _, href := range []string{"https://example.test/hosts/host-1", "//example.test/hosts/host-1", "/hosts/../jobs", "/jobs/job-1", "/hosts/host-1?retry=1"} {
		if safeJobRetryHref(href) {
			t.Fatalf("accepted %s", href)
		}
	}
}

func TestJobPollKeepsFinishedElapsedBlank(t *testing.T) {
	data, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	marker := "if (elapsed)"
	start := strings.Index(script, marker)
	if start < 0 {
		t.Fatal("elapsed update missing")
	}
	end := strings.Index(script[start:], "if (progress)")
	if end < 0 {
		t.Fatal("progress update missing")
	}
	block := script[start : start+end]
	if !strings.Contains(block, "job.status === 'running'") || !strings.Contains(block, "''") {
		t.Fatalf("finished poll still fills elapsed: %s", block)
	}
}

func TestJobPollInsertsFailureReturnLinkWithoutReplay(t *testing.T) {
	data, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{"job.retry_href", "job.retry_label", "getElementById('job-retry')", "这里不会自动重做"} {
		if !strings.Contains(script, want) {
			t.Fatalf("poll script missing %s", want)
		}
	}
	if strings.Contains(script, "重新执行") || strings.Contains(script, "/retry") {
		t.Fatal("poll script offered to replay the failed job")
	}
}
