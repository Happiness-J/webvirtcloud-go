package jobs

import (
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestEventForFailedJob(t *testing.T) {
	if got := eventForFailedJob(&store.Job{Kind: "backup-policy", ArgsJSON: `["checkpoint-create-as","web"]`}); got != "backup.failed" {
		t.Fatalf("backup = %s", got)
	}
	if got := eventForFailedJob(&store.Job{Kind: "vm-action", ArgsJSON: `["destroy","web"]`}); got != "vm.forced_off" {
		t.Fatalf("destroy = %s", got)
	}
	if got := eventForFailedJob(&store.Job{Kind: "vm-action", ArgsJSON: `["shutdown","web"]`}); got != "" {
		t.Fatalf("shutdown = %s", got)
	}
}

func TestJobFailureDetailHidesSensitiveError(t *testing.T) {
	hidden := jobFailureDetail(&store.Job{Sensitive: true}, "failed", "secret=do-not-send token=abc")
	if hidden["error"] != nil || hidden["status"] != "failed" {
		t.Fatalf("hidden = %#v", hidden)
	}
	shown := jobFailureDetail(&store.Job{}, "failed", "guest stopped")
	if shown["error"] != "guest stopped" {
		t.Fatalf("shown = %#v", shown)
	}
}
