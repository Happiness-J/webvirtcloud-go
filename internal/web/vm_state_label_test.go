package web

import "testing"

func TestVMStateLabelNamesPausedSeparately(t *testing.T) {
	if got := vmStateLabel("paused"); got != "已挂起" {
		t.Fatalf("paused = %q", got)
	}
	if got := vmStateLabel("running"); got != "运行中" {
		t.Fatalf("running = %q", got)
	}
	if got := vmStateLabel("  "); got != "未知" {
		t.Fatalf("blank = %q", got)
	}
	if got := vmStateLabel("blocked"); got != "blocked" {
		t.Fatalf("unknown state = %q", got)
	}
	if got := vmStateLabel("shutdown"); got != "正在关机" || got == vmStateLabel("shut off") {
		t.Fatalf("in-progress shutdown = %q", got)
	}
}
