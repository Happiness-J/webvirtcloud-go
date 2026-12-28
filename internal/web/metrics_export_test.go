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
