package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRepeatedFailureTargetsCountsSameName(t *testing.T) {
	jobs := []store.Job{
		{Status: "failed", Label: "web: start", HostName: "compute"},
		{Status: "failed", Label: "web: shutdown", HostName: "compute"},
		{Status: "failed", Label: "扩容卷 images/data +10G"},
		{Status: "failed", Label: "删除卷 images/data"},
		{Status: "failed", Label: "db: start"},
		{Status: "succeeded", Label: "web: start"},
		{Status: "failed", Label: "virsh [敏感参数已隐藏]"},
	}
	got := repeatedFailureTargets(jobs)
	if len(got) != 2 || got[0].Name != "web" || got[0].Count != 2 || got[0].Host != "compute" || got[1].Name != "images/data" || got[1].Count != 2 {
		t.Fatalf("targets = %#v", got)
	}
	if got[0].JobHref != "" || got[0].VMHref != "" || got[1].JobHref != "" || got[1].VMHref != "" {
		t.Fatalf("links invented without ids: %#v", got)
	}
}

func TestRepeatedFailureTargetsLinkNewestFailure(t *testing.T) {
	vmJob := "job_" + strings.Repeat("a", 32)
	olderVM := "job_" + strings.Repeat("b", 32)
	volumeJob := "job_" + strings.Repeat("c", 32)
	hostID := "host_" + strings.Repeat("d", 32)
	jobs := []store.Job{
		{ID: vmJob, Status: "failed", Label: "web: start", HostName: "compute", HostID: hostID, Kind: "vm-action"},
		{ID: olderVM, Status: "failed", Label: "web: shutdown", HostName: "compute", HostID: hostID, Kind: "vm-action"},
		{ID: volumeJob, Status: "failed", Label: "扩容卷 images/data +10G", HostID: hostID, Kind: "storage-action"},
		{Status: "failed", Label: "删除卷 images/data", HostID: hostID, Kind: "storage-action"},
		{ID: "job_" + strings.Repeat("e", 32), Status: "failed", Label: "启动 images/data", HostID: hostID, Kind: "storage-action"},
		{ID: "not-a-job", Status: "failed", Label: "启动 plain", HostID: hostID, Kind: "vm-action"},
		{ID: "not-a-job", Status: "failed", Label: "启动 plain"},
		{ID: "job_" + strings.Repeat("f", 32), Status: "failed", Label: "启动 bad/name", HostID: "host_short", Kind: "vm-action"},
		{ID: "job_" + strings.Repeat("f", 32), Status: "failed", Label: "停止 bad/name", HostID: "host_short", Kind: "vm-action"},
	}
	got := repeatedFailureTargets(jobs)
	if len(got) != 4 {
		t.Fatalf("targets = %#v", got)
	}
	if got[0].Name != "web" || got[0].JobHref != "/jobs/"+vmJob || got[0].VMHref != "/hosts/"+hostID+"/vms/web" {
		t.Fatalf("vm target = %#v", got[0])
	}
	if got[1].Name != "images/data" || got[1].JobHref != "/jobs/"+volumeJob || got[1].VMHref != "" {
		t.Fatalf("volume target = %#v", got[1])
	}
	if got[2].Name != "plain" || got[2].JobHref != "" || got[2].VMHref != "" {
		t.Fatalf("plain target = %#v", got[2])
	}
	if got[3].Name != "bad/name" || got[3].JobHref == "" || got[3].VMHref != "" {
		t.Fatalf("unsafe vm name = %#v", got[3])
	}
}

func TestFailureTargetNameSkipsPlainErrors(t *testing.T) {
	if got := failureTargetName("虚拟机名称无效"); got != "" {
		t.Fatalf("plain error became a target: %q", got)
	}
}

func TestJobsPageRendersRepeatedTargets(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "jobs", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Jobs": []store.Job{}, "Stats": store.QueueStats{}, "Page": 1, "HasNext": false,
		"FailureGroups":  []failureCategory{},
		"FailureTargets": []failureTarget{{Name: "web", Count: 3, Host: "compute", JobHref: "/jobs/job_" + strings.Repeat("a", 32), VMHref: "/hosts/host_" + strings.Repeat("b", 32) + "/vms/web"}, {Name: "images/data", Count: 2}},
	}}
	var rendered strings.Builder
	if err := templates["jobs"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	jobHref := "/jobs/job_" + strings.Repeat("a", 32)
	vmHref := "/hosts/host_" + strings.Repeat("b", 32) + "/vms/web"
	for _, want := range []string{"同一目标", "web", "3", "不会重试", "table-wrap", `href="` + jobHref + `"`, `href="` + vmHref + `"`, "打开虚拟机", ">images/data<"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
	if strings.Contains(body, `href="">images/data`) || strings.Contains(body, "images/data</a>") {
		t.Fatalf("volume row became a link:\n%s", body)
	}
}
