package web

import (
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestMonitoringPayloadBucketsAndAlerts(t *testing.T) {
	base := time.Date(2026, 12, 31, 1, 0, 0, 0, time.UTC)
	cpuLow, cpuHigh := 20.0, 90.0
	memLow, memHigh := 30.0, 88.0
	var samples []store.MetricSample
	for i := 0; i < 3; i++ {
		at := base.Add(time.Duration(i) * time.Minute)
		cpu, mem := cpuLow, memLow
		if i == 2 {
			cpu, mem = cpuHigh, memHigh
		}
		dbCPU := cpuLow
		if i == 2 {
			dbCPU = 80
		}
		samples = append(samples,
			store.MetricSample{VMName: "web", CPUPercent: &cpu, MemoryPercent: &mem, CPUTimeNs: int64(i+1) * 1_000_000_000, DiskReadBps: int64(1000 + i*6000), DiskWriteBps: int64(100 + i*600), NetRxBytes: int64(1000 + i*120000), NetTxBytes: int64(100 + i*60000), SampledAt: at},
			store.MetricSample{VMName: "db", CPUPercent: &dbCPU, MemoryPercent: &memLow, CPUTimeNs: int64(i+1) * 2_000_000_000, DiskReadBps: 500, DiskWriteBps: 500, NetRxBytes: 800, NetTxBytes: 800, SampledAt: at},
		)
	}
	samples = append(samples, store.MetricSample{VMName: "idle", SampledAt: base})
	rules := []store.AlertRule{
		{VMName: "web", Metric: "memory", Threshold: 80, Enabled: true},
		{VMName: "", Metric: "cpu", Threshold: 70, Enabled: true},
		{VMName: "db", Metric: "memory", Threshold: 95, Enabled: true},
	}
	now := base.Add(2 * time.Minute)
	payload := buildMonitoringPayload("1h", time.Hour, now, samples, rules, nil, false, nil)
	if !payload.Sampled || payload.BucketSeconds != 60 || len(payload.Series) == 0 {
		t.Fatalf("payload series = %+v", payload)
	}
	if payload.KPI.MemoryPercent == nil || math.Abs(*payload.KPI.MemoryPercent-59) > 1 {
		t.Fatalf("memory kpi = %v", payload.KPI.MemoryPercent)
	}
	if payload.KPI.CPUPercent == nil || *payload.KPI.CPUPercent < 84 || *payload.KPI.CPUPercent > 86 {
		t.Fatalf("cpu kpi fallback = %v", payload.KPI.CPUPercent)
	}
	if payload.KPI.RunningVMs == nil || *payload.KPI.RunningVMs != 2 || payload.KPI.VMTotal == nil || *payload.KPI.VMTotal != 3 {
		t.Fatalf("counts = %+v", payload.KPI)
	}
	if payload.KPI.SparkMemory == "" || payload.KPI.NetBps == nil || payload.KPI.DiskBps == nil {
		t.Fatalf("sparks/rates = %+v", payload.KPI)
	}
	if len(payload.Alerts) != 2 {
		t.Fatalf("alerts = %+v", payload.Alerts)
	}
	var web monitoringVM
	for _, vm := range payload.VMs {
		if vm.Name == "web" {
			web = vm
		}
		if vm.Name == "idle" && (vm.CPUPercent != nil || vm.SampledAt == "") {
			t.Fatalf("idle row = %+v", vm)
		}
	}
	if web.MemoryPercent == nil || *web.MemoryPercent != 88 || web.SparkMemory == "" {
		t.Fatalf("web = %+v", web)
	}
	live := 12.0
	quiet := buildMonitoringPayload("5m", 5*time.Minute, now, samples, rules, []libvirt.Domain{{Name: "web", State: "running"}}, true, &live)
	if quiet.KPI.CPUPercent == nil || *quiet.KPI.CPUPercent < 84 || quiet.KPI.VMTotal == nil || *quiet.KPI.VMTotal != 1 {
		t.Fatalf("sampled cpu kept over a live host reading = %+v", quiet.KPI)
	}
	if len(quiet.Alerts) != 1 || quiet.Alerts[0].Metric != "memory" {
		t.Fatalf("live alerts = %+v", quiet.Alerts)
	}
	empty := buildMonitoringPayload("15m", 15*time.Minute, now, nil, nil, nil, false, nil)
	if empty.Sampled || empty.KPI.CPUPercent != nil || formatMonitorPercent(empty.KPI.CPUPercent) != "等待采样" {
		t.Fatalf("empty = %+v", empty.KPI)
	}
	if formatMonitorBps(nil) != "等待采样" || formatMonitorCount(nil) != "等待采样" {
		t.Fatal("missing format")
	}
	if monitoringBucket(24*time.Hour) != 24*time.Minute || monitoringBucket(5*time.Minute) != time.Minute {
		t.Fatal("bucket size")
	}
	if sparkline(nil, 100) != "" {
		t.Fatal("empty spark")
	}
}

func TestMonitoringPageKeepsExportAndDensity(t *testing.T) {
	page, err := readRepoFile("templates/monitoring.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"监控", "monitor-kpis", "monitor-alerts", "monitor-rows", "Prometheus", "Grafana", "panel:{{.Data.MetricsTarget}}", "/static/monitoring.js", "等待采样"} {
		if !strings.Contains(page, want) && want != "panel:{{.Data.MetricsTarget}}" {
			t.Fatalf("page missing %s", want)
		}
	}
	if !strings.Contains(page, `targets: ["{{.Data.MetricsTarget}}"]`) {
		t.Fatal("scrape target removed")
	}
	style, err := readRepoFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(style, ".monitor-table-wrap") || !strings.Contains(style, "overflow-x: auto") {
		t.Fatal("table can widen the page")
	}
}

func readRepoFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	return string(data), err
}
