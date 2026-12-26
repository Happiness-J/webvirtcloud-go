package jobs

import (
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestProbeCPUPercentMatchesOperationsIdle(t *testing.T) {
	// usage folds in iowait and guest time. The operations page reports
	// 100-idle, and placement must use that same instantaneous reading.
	output := "user: 6.8%\nsystem: 3.1%\nidle: 88.2%\niowait: 0.8%\nguest: 1.2%\nusage: 9.9%\n"
	if got := cpuUsedPercent(output); got < 11.79 || got > 11.81 {
		t.Fatalf("cpu = %v, want 100-idle", got)
	}
	if got := cpuUsedPercent("usage: 9.9%\n"); got != 0 {
		t.Fatalf("missing idle = %v", got)
	}
	if got := cpuUsedPercent("idle: 110%\nusage: 0%\n"); got != 0 {
		t.Fatalf("idle above 100 = %v", got)
	}
}

func TestProbeMemoryPercentMatchesOperationsAvailable(t *testing.T) {
	output := "total  : 1000000 KiB\nfree   : 250000 KiB\nbuffers: 50000 KiB\ncached : 200000 KiB\n"
	if got := memoryUsedPercent(output); got != 50 {
		t.Fatalf("memory = %v, want cache treated as available", got)
	}
	if got := memoryUsedPercent("total: 1000 KiB\nfree: 1500 KiB\n"); got != 0 {
		t.Fatalf("free above total = %v", got)
	}
}

func TestProbeRunningCountIgnoresBlankLines(t *testing.T) {
	if got := countRunning("web\n\n db \n"); got != 2 {
		t.Fatalf("running = %d", got)
	}
	if got := countRunning("\n"); got != 0 {
		t.Fatalf("empty list = %d", got)
	}
}

func TestHostHealthFailuresStayWithinCap(t *testing.T) {
	if got := nextHostHealthFailures(0); got != 1 {
		t.Fatalf("first miss = %d", got)
	}
	if got := nextHostHealthFailures(store.MaxHostHealthFailures); got != store.MaxHostHealthFailures {
		t.Fatalf("cap = %d", got)
	}
	if got := nextHostHealthFailures(-4); got != 1 {
		t.Fatalf("negative previous = %d", got)
	}
}
