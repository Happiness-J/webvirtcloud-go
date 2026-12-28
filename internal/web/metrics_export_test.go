package web

import (
	"testing"

	"webvirtcloud-go/internal/libvirt"
)

func TestPromLabelEscapes(t *testing.T) {
	if got := promLabel("a\"b\\c"); got != "\"a\\\"b\\\\c\"" {
		t.Fatalf("label %s", got)
	}
	if got := promLabel("vm\nnext"); got != "\"vm\\nnext\"" {
		t.Fatalf("newline label %s", got)
	}
}

func TestParseMetricNumber(t *testing.T) {
	if value, ok := parseMetricNumber("12.5 %"); !ok || value != 12.5 {
		t.Fatalf("%v %v", value, ok)
	}
	if _, ok := parseMetricNumber("n/a"); ok {
		t.Fatal("accepted text")
	}
}

func TestHostCPUMetricUsesIdle(t *testing.T) {
	stats := libvirt.HostResourceStats{CPUStats: map[string]string{"usage": "91.5%", "idle": "67.0"}}
	line, ok := hostCPUMetric(`"panel"`, stats)
	if !ok || line != `wvc_host_cpu_percent{host="panel"} 33` {
		t.Fatalf("line = %q, %v", line, ok)
	}
}

func TestHostCPUMetricOmitsUsageWithoutIdle(t *testing.T) {
	stats := libvirt.HostResourceStats{CPUStats: map[string]string{"usage": "91.5%"}}
	if line, ok := hostCPUMetric(`"panel"`, stats); ok {
		t.Fatalf("usage without idle published %q", line)
	}
}

func TestHostMemoryMetricsUseAvailable(t *testing.T) {
	memory := map[string]string{
		"total":   "1000000 KiB",
		"free":    "250000 KiB",
		"buffers": "50000 KiB",
		"cached":  "200000 KiB",
	}
	got := hostMemoryMetrics(`"panel"`, memory)
	want := []string{
		`wvc_host_memory_bytes{host="panel",kind="total"} 1024000000`,
		`wvc_host_memory_bytes{host="panel",kind="available"} 512000000`,
		`wvc_host_memory_bytes{host="panel",kind="used"} 512000000`,
	}
	if len(got) != len(want) {
		t.Fatalf("lines = %#v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("line %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestHostMemoryMetricsOmitFreeAboveTotal(t *testing.T) {
	if got := hostMemoryMetrics(`"panel"`, map[string]string{"total": "1000 KiB", "free": "1500 KiB"}); got != nil {
		t.Fatalf("published %#v", got)
	}
	if got := hostMemoryMetrics(`"panel"`, map[string]string{"free": "1000 KiB"}); got != nil {
		t.Fatalf("published without total %#v", got)
	}
	// Buffers and cache can overlap. Their sum above the total is the same
	// gap as free above the total, not an idle host.
	overflow := map[string]string{"total": "1000 KiB", "free": "900 KiB", "buffers": "200 KiB", "cached": "200 KiB"}
	if got := hostMemoryMetrics(`"panel"`, overflow); got != nil {
		t.Fatalf("published cache above total %#v", got)
	}
	summary := resourceSummary(nil, overflow)
	if summary[1].Value != "不可用" || summary[2].Value != "不可用" {
		t.Fatalf("operations summary = %#v", summary)
	}
	if got := hostMemoryMetrics(`"panel"`, map[string]string{"total": "1000 KiB", "free": "400 KiB", "cached": "n/a"}); got != nil {
		t.Fatalf("published unreadable cache %#v", got)
	}
}
