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

func TestProbeCPUPercentReadsLocalizedIdle(t *testing.T) {
	output := "用法：        17.6%\n用户：        14.8%\n系统：         2.8%\n闲置：        80.3%\niowait:           0.3%\n客户机：      1.9%\n"
	if got := cpuUsedPercent(output); got < 19.69 || got > 19.71 {
		t.Fatalf("localized cpu = %v, want 100-idle", got)
	}
	english := "usage:           13.7%\nuser:            11.2%\nsystem:           2.5%\nidle:            85.4%\niowait:           0.0%\nguest:            0.9%\n"
	if got := cpuUsedPercent(english); got < 14.59 || got > 14.61 {
		t.Fatalf("english cpu changed = %v", got)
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
	overflow := "total: 1000 KiB\nfree: 900 KiB\nbuffers: 200 KiB\ncached: 200 KiB\n"
	if _, ok := memoryUsedPercentPresent(overflow); ok {
		t.Fatal("cache above total was treated as a memory sample")
	}
	if _, ok := memoryUsedPercentPresent("total: 1000 KiB\nfree: 400 KiB\ncached: n/a\n"); ok {
		t.Fatal("unreadable cache was ignored and the host was treated as busy")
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

func TestProbeSampleKeepsLastLoadWhenStatsMissing(t *testing.T) {
	cpu := "user: 6.8%\nsystem: 3.1%\nidle: 88.2%\niowait: 0.8%\n"
	mem := "total  : 1000000 KiB\nfree   : 250000 KiB\nbuffers: 50000 KiB\ncached : 200000 KiB\n"
	previous := store.HostHealth{CPUPercent: 40, MemPercent: 55}
	cpuPercent, memPercent, known := hostLoadSample(cpu, mem, previous, true)
	if !known || cpuPercent < 11.79 || cpuPercent > 11.81 || memPercent != 50 {
		t.Fatalf("complete sample = %v %v known=%v", cpuPercent, memPercent, known)
	}
	// A genuinely idle host is still a measured zero, not a missing sample.
	cpuPercent, memPercent, known = hostLoadSample("user: 0.0%\nsystem: 0.0%\nidle: 100.0%\n", "total: 1000 KiB\nfree: 1000 KiB\n", previous, true)
	if !known || cpuPercent != 0 || memPercent != 0 {
		t.Fatalf("measured idle = %v %v known=%v", cpuPercent, memPercent, known)
	}
	cpuPercent, memPercent, known = hostLoadSample("usage: 9.9%\n", mem, previous, true)
	if known || cpuPercent != 40 || memPercent != 55 {
		t.Fatalf("missing idle replaced the last load: %v %v known=%v", cpuPercent, memPercent, known)
	}
	cpuPercent, memPercent, known = hostLoadSample(cpu, "free: 1000 KiB\n", previous, true)
	if known || cpuPercent != 40 || memPercent != 55 {
		t.Fatalf("missing memory total replaced the last load: %v %v known=%v", cpuPercent, memPercent, known)
	}
	cpuPercent, memPercent, known = hostLoadSample("usage: 9.9%\n", "free: 1500 KiB\ntotal: 1000 KiB\n", store.HostHealth{}, true)
	if known || cpuPercent != 0 || memPercent != 0 {
		t.Fatalf("first incomplete sample = %v %v known=%v", cpuPercent, memPercent, known)
	}
	cpuPercent, memPercent, known = hostLoadSample(cpu, "total: 1000 KiB\nfree: 900 KiB\nbuffers: 200 KiB\ncached: 200 KiB\n", previous, true)
	if known || cpuPercent != 40 || memPercent != 55 {
		t.Fatalf("cache above total replaced the last load: %v %v known=%v", cpuPercent, memPercent, known)
	}
	// virsh can print a partial table and still exit non-zero. That output is
	// not a sample, even when the text would otherwise parse as idle.
	cpuPercent, memPercent, known = hostLoadSample("idle: 100.0%\n", "total: 1000 KiB\nfree: 1000 KiB\n", previous, false)
	if known || cpuPercent != 40 || memPercent != 55 {
		t.Fatalf("failed stats command replaced the last load: %v %v known=%v", cpuPercent, memPercent, known)
	}
}
