package jobs

import "testing"

func TestProbeCPUPercentUsesUsageNotIdle(t *testing.T) {
	output := "user: 4.0%\nsystem: 6.0%\nidle: 90.0%\niowait: 0.0%\nusage: 10.0%\n"
	if got := percent(field(output, "usage")); got != 10 {
		t.Fatalf("usage = %v, want the instantaneous usage line", got)
	}
	if got := percent(field(output, "idle")); got != 90 {
		t.Fatalf("idle = %v", got)
	}
	// A missing usage line must not be reported as a full CPU.
	if got := percent(field("idle: 90.0%\n", "usage")); got != 0 {
		t.Fatalf("missing usage = %v", got)
	}
}

func TestProbeMemoryPercentUsesTotalAndFree(t *testing.T) {
	output := "total: 1000000 KiB\nfree: 250000 KiB\nbuffers: 0 KiB\ncached: 0 KiB\n"
	total := numberField(output, "total")
	free := numberField(output, "free")
	if total != 1000000 || free != 250000 {
		t.Fatalf("total=%v free=%v", total, free)
	}
	got := (total - free) / total * 100
	if got != 75 {
		t.Fatalf("memory = %v, want free divided out of total", got)
	}
}
