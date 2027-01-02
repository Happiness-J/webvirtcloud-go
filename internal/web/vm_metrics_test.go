package web

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestMetricWindowRejectsUnknownRange(t *testing.T) {
	window, label, ok := metricWindow("")
	if !ok || label != "1h" || window != time.Hour {
		t.Fatalf("default range = %s %s %v", window, label, ok)
	}
	window, label, ok = metricWindow("24h")
	if !ok || label != "24h" || window != 24*time.Hour {
		t.Fatalf("range 24h = %s %s %v", window, label, ok)
	}
	for _, raw := range []string{"5m", "15m"} {
		window, label, ok := metricWindow(raw)
		if !ok || label != raw {
			t.Fatalf("range %q = %s %s %v", raw, window, label, ok)
		}
	}
	if _, _, ok := metricWindow("7d"); ok {
		t.Fatal("accepted a range the chart does not offer")
	}
}

func TestMetricChartKeepsEmptyRangeAndDerivesRates(t *testing.T) {
	if got := metricChartPoints(nil); len(got) != 0 {
		t.Fatalf("empty history = %#v", got)
	}
	base := time.Date(2026, 12, 22, 1, 0, 0, 0, time.UTC)
	points := metricChartPoints([]store.MetricSample{
		{CPUTimeNs: 0, DiskReadBps: 100, DiskWriteBps: 0, NetRxBytes: 1000, NetTxBytes: 0, MemoryPercent: floatPtr(10), SampledAt: base},
		{CPUTimeNs: 600_000_000, DiskReadBps: 4600, DiskWriteBps: 600, NetRxBytes: 7000, NetTxBytes: 1200, MemoryPercent: floatPtr(40), SampledAt: base.Add(time.Minute)},
	})
	if len(points) != 2 || points[0].DiskReadBps != nil || points[0].NetRxBps != nil || points[0].CPUPercent != nil {
		t.Fatalf("first point invented a rate: %+v", points)
	}
	if points[1].At.IsZero() || !points[1].At.Equal(points[1].SampledAt) {
		t.Fatalf("chart time = %s, sampled %s", points[1].At, points[1].SampledAt)
	}
	if points[1].CPUPercent == nil || *points[1].CPUPercent < 0.99 || *points[1].CPUPercent > 1.01 || points[1].MemoryPercent == nil || *points[1].MemoryPercent != 40 {
		t.Fatalf("cpu/memory = %+v", points[1])
	}
	if points[1].DiskReadBps == nil || *points[1].DiskReadBps != 75 || points[1].DiskWriteBps == nil || *points[1].DiskWriteBps != 10 || points[1].NetRxBps == nil || *points[1].NetRxBps != 100 || points[1].NetTxBps == nil || *points[1].NetTxBps != 20 {
		t.Fatalf("rates = %+v", points[1])
	}
	idle := metricChartPoints([]store.MetricSample{
		{DiskReadBps: 512, NetRxBytes: 0, SampledAt: base},
		{DiskReadBps: 512, NetRxBytes: 0, SampledAt: base.Add(time.Minute)},
	})
	if idle[1].DiskReadBps == nil || *idle[1].DiskReadBps != 0 || idle[1].NetRxBps == nil || *idle[1].NetRxBps != 0 {
		t.Fatalf("unchanged counters = %+v", idle[1])
	}
	missing := metricChartPoints([]store.MetricSample{{CPUTimeNs: 1, SampledAt: base}})
	if missing[0].MemoryPercent != nil {
		t.Fatalf("unreported guest memory = %v", missing[0].MemoryPercent)
	}
	measured := metricChartPoints([]store.MetricSample{{MemoryPercent: floatPtr(0), SampledAt: base}})
	if measured[0].MemoryPercent == nil || *measured[0].MemoryPercent != 0 {
		t.Fatalf("measured zero memory = %v", measured[0].MemoryPercent)
	}
	idleCPU := metricChartPoints([]store.MetricSample{
		{CPUTimeNs: 1_000_000_000, CPUPercent: floatPtr(0), SampledAt: base},
		{CPUTimeNs: 1_000_000_000, CPUPercent: floatPtr(0), SampledAt: base.Add(time.Minute)},
	})
	if idleCPU[0].CPUPercent != nil || idleCPU[1].CPUPercent == nil || *idleCPU[1].CPUPercent != 0 {
		t.Fatalf("measured zero cpu = %+v", idleCPU)
	}
	// A guest that never accumulated CPU time is still idle. The first stored
	// zero has no previous sample, so only the following zero is a measurement.
	afterBaseline := metricChartPoints([]store.MetricSample{
		{CPUTimeNs: 0, SampledAt: base},
		{CPUTimeNs: 0, CPUPercent: floatPtr(0), SampledAt: base.Add(time.Minute)},
	})
	if afterBaseline[0].CPUPercent != nil || afterBaseline[1].CPUPercent == nil || *afterBaseline[1].CPUPercent != 0 {
		t.Fatalf("idle after a zero baseline = %+v", afterBaseline)
	}
	unreported := metricChartPoints([]store.MetricSample{
		{CPUTimeNs: 0, SampledAt: base},
		{CPUTimeNs: 0, CPUPercent: floatPtr(0), SampledAt: base.Add(time.Minute)},
	})
	if unreported[1].CPUPercent == nil || *unreported[1].CPUPercent != 0 {
		t.Fatalf("explicit idle after an empty baseline = %+v", unreported[1])
	}
	wrapped := metricChartPoints([]store.MetricSample{
		{CPUTimeNs: 50, CPUPercent: floatPtr(0), SampledAt: base},
		{CPUTimeNs: 10, CPUPercent: floatPtr(0), SampledAt: base.Add(time.Minute)},
	})
	if wrapped[1].CPUPercent != nil {
		t.Fatalf("backwards cpu time drawn as idle: %+v", wrapped[1])
	}
}

func floatPtr(value float64) *float64 { return &value }

func TestVMHistoryShowsEverySeriesAndEmptyRange(t *testing.T) {
	page, err := os.ReadFile("templates/vm_detail.html")
	if err != nil {
		t.Fatal(err)
	}
	body := string(page)
	for _, want := range []string{`data-series="cpu"`, `data-series="memory"`, `data-series="disk-read"`, `data-series="disk-write"`, `data-series="net-rx"`, `data-series="net-tx"`, `data-series="net"`, `data-series="disk"`, `data-history-range="5m"`, `data-history-range="15m"`, `data-history-range="1h"`, `data-history-range="6h"`, `data-history-range="24h"`, `id="vm-history-live"`, `id="vm-history-kpis"`, `id="vm-history-alerts"`, `id="vm-history-rows"`, `number-flow`, `class="spark"`, `data-kpi="cpu"`, `data-kpi="memory"`, `data-kpi="net"`, `data-kpi="disk"`, `data-note>等待采样`, `data-axis="cpu"`, `data-axis="memory"`, `data-axis="net"`, `data-axis="disk"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("history chart missing %s", want)
		}
	}
	for _, stale := range []string{"最近采样", "气球占用", "收 + 发", "读 + 写"} {
		if strings.Contains(body, stale) {
			t.Fatalf("kpi note still uses a static label %q", stale)
		}
	}
	script, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(script)
	for _, want := range []string{"所选范围没有采样", "等待下一次采样", "已关机，不再采样", "计数已重置", "采样间隔 ", "data-history-range", "NetRxBytes", "BlockReadBytes", "seriesHasBaseline", "wvcMonitorChart", "closePath", "vm-history-live", "visibilitychange", "页面提示 90.0%", "number-flow", "均值 ", "峰值 ", "收 ${", "发 ${", "读 ${", "写 ${", "note.textContent = noteText", "paintAxis", "axisScale"} {
		if !strings.Contains(js, want) {
			t.Fatalf("history script missing %s", want)
		}
	}
	if !strings.Contains(js, "vm.BlockReadBytes < previousDisk.read || vm.BlockWriteBytes < previousDisk.write") || !strings.Contains(js, "vm.NetRxBytes < previousNet.rx || vm.NetTxBytes < previousNet.tx") {
		t.Fatal("a backwards disk or network counter is treated as zero traffic")
	}
	if !strings.Contains(js, "paintMessage(canvas, '等待下一次采样')") {
		t.Fatal("a single baseline sample is painted as a zero line")
	}
	if !strings.Contains(js, "ctx.fill()") || !strings.Contains(js, "liveDelay") {
		t.Fatal("history charts stay strokes or ignore the live pause")
	}
	if !strings.Contains(js, "if (spec.length === 1)") {
		t.Fatal("network and disk both fill an area instead of staying strokes")
	}
	if !strings.Contains(js, "return sample.DiskReadBps != null;") || !strings.Contains(js, "return sample.CPUPercent != null;") || !strings.Contains(js, "return sample.MemoryPercent != null;") {
		t.Fatal("chart treats a measured zero the same as a missing baseline")
	}
	style, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(style)
	for _, want := range []string{
		"#vm-history .monitor-axis",
		"font-variant-numeric:tabular-nums",
		"#vm-history .monitor-plot canvas[hidden]{display:none}",
		"#vm-history .monitor-plot{overflow:hidden}",
		"#vm-history .monitor-kpi{justify-content:stretch;justify-items:center;align-content:center;align-items:center;gap:8px;min-height:152px;padding:18px 16px 16px;text-align:center}",
		"#vm-history .monitor-kpi .monitor-value{display:flex;align-items:center;justify-content:center;gap:3px;width:100%;min-height:48px;font-size:32px;line-height:1}",
		"#vm-history .monitor-kpi .spark{width:min(100%,220px);height:28px}",
	} {
		if !strings.Contains(css, want) {
			t.Fatalf("vm history chart containment missing %s", want)
		}
	}
}

func TestVMKPISubmetricsFromSamples(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	cmd := exec.Command("node", "static/kpi_notes_check.cjs")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("kpi notes: %v\n%s", err, out)
	}
}

func TestShortCPUTimeIsNotBlank(t *testing.T) {
	if got := formatCPUTime(580_000_000); got == "-" || !strings.Contains(got, "秒") {
		t.Fatalf("formatCPUTime(580ms) = %q", got)
	}
	if got := formatCPUTime(0); got != "-" {
		t.Fatalf("zero cpu = %q", got)
	}
}

func TestShutOffDiskUsesAllocation(t *testing.T) {
	views := dashboardVMViews("host", []libvirt.DomainResourceStats{{
		Name: "guest", State: "shut off", CPUTimeNanos: 240_000_000,
		BalloonMaximum: 1 << 20, BlockCapacity: 1 << 30, BlockAllocation: 324 * 1024, BlockPhysical: (1 << 30) + 393216,
	}})
	if len(views) != 1 || !strings.Contains(views[0].Disk, "324.0 KiB") || strings.Contains(views[0].Disk, "1.0 GiB · 文件 1.0") {
		t.Fatalf("disk = %q", views[0].Disk)
	}
	if views[0].CPU != "累计 不足 1 秒" {
		t.Fatalf("cpu = %q", views[0].CPU)
	}
}
