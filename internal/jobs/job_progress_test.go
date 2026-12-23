package jobs

import (
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRunningJobProgressNamesTheStageWithoutAPercentage(t *testing.T) {
	cases := []struct {
		tool  string
		kind  string
		args  string
		label string
		want  string
	}{
		{tool: "virt-clone", kind: "vm-clone", args: `["--original","web","--name","web-2","--auto-clone"]`, want: "正在完整复制磁盘"},
		{tool: "virsh", kind: "backup-policy", args: `["checkpoint-create-as","web","nightly"]`, want: "正在创建检查点"},
		{tool: "virsh", kind: "vm-action", args: `["snapshot-create-as","web","manual"]`, want: "正在创建检查点"},
		{tool: "virt-install", kind: "vm-create", args: `["--name","web"]`, want: "正在创建虚拟机"},
		{tool: "virsh", kind: "vm-action", args: `["start","web"]`, label: "启动 web", want: "正在执行：启动 web"},
	}
	for _, tc := range cases {
		got := runningJobProgress(&store.Job{Tool: tc.tool, Kind: tc.kind, ArgsJSON: tc.args, Label: tc.label})
		if got != tc.want {
			t.Fatalf("progress(%s %s) = %q, want %q", tc.tool, tc.args, got, tc.want)
		}
		if containsPercent(got) {
			t.Fatalf("progress invented a percentage: %q", got)
		}
	}
}

func containsPercent(value string) bool {
	for _, digit := range value {
		if digit == '%' {
			return true
		}
	}
	return false
}
