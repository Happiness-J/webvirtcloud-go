package jobs

import (
	"testing"
	"time"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestMetricSampleMatchesDomstatsInterval(t *testing.T) {
	now := time.Date(2026, 12, 22, 1, 0, 0, 0, time.UTC)
	previous := &store.MetricSample{
		CPUTimeNs: 1_000_000_000, DiskReadBps: 1000, DiskWriteBps: 2000,
		NetRxBytes: 4000, NetTxBytes: 8000, SampledAt: now.Add(-time.Minute),
	}
	item := libvirt.DomainResourceStats{
		Name: "guest", State: "running", VCPUs: 1, CPUTimeNanos: 1_600_000_000,
		BalloonMaximum: 1024, BalloonAvailable: 1024, BalloonUnused: 768, BalloonRSS: 256,
		BlockReadBytes: 7000, BlockWriteBytes: 2000,
		NetRxBytes: 10000, NetTxBytes: 8000,
	}
	got := metricSampleFromStats("host", item, previous, now)
	if got.CPUPercent == nil || *got.CPUPercent < 0.99 || *got.CPUPercent > 1.01 {
		t.Fatalf("cpu = %v, want 1%% over 60s", got.CPUPercent)
	}
	if got.MemoryPercent == nil || *got.MemoryPercent < 24.9 || *got.MemoryPercent > 25.1 {
		t.Fatalf("memory = %v, want 25", got.MemoryPercent)
	}
	if got.DiskReadBps != 7000 || got.DiskWriteBps != 2000 || got.NetRxBytes != 10000 || got.NetTxBytes != 8000 || got.CPUTimeNs != 1_600_000_000 {
		t.Fatalf("counters = %+v", got)
	}
}

func TestMetricMemoryIgnoresHostRSS(t *testing.T) {
	item := libvirt.DomainResourceStats{BalloonMaximum: 1024, BalloonRSS: 256}
	if got := metricMemoryPercent(item); got != nil {
		t.Fatalf("rss-only memory = %v, want unreported", got)
	}
	zero := libvirt.DomainResourceStats{BalloonMaximum: 1024, BalloonAvailable: 1024, BalloonUnused: 1024}
	reported := metricMemoryPercent(zero)
	if reported == nil || *reported != 0 {
		t.Fatalf("measured zero = %v", reported)
	}
}
func TestMetricSampleSkipsRateWithoutPreviousPoint(t *testing.T) {
	item := libvirt.DomainResourceStats{Name: "guest", State: "running", CPUTimeNanos: 5_000_000_000, BlockReadBytes: 99, NetRxBytes: 50}
	got := metricSampleFromStats("host", item, nil, time.Now())
	if got.CPUPercent != nil || got.DiskReadBps != 99 || got.NetRxBytes != 50 {
		t.Fatalf("first sample = %+v", got)
	}
	idle := metricSampleFromStats("host", libvirt.DomainResourceStats{Name: "guest", CPUTimeNanos: 0}, &store.MetricSample{CPUTimeNs: 0, SampledAt: time.Now().Add(-time.Minute)}, time.Now())
	if idle.CPUPercent == nil || *idle.CPUPercent != 0 {
		t.Fatalf("idle after a zero baseline = %v", idle.CPUPercent)
	}
}

func TestMetricCounterAboveSignedRangeIsNotWrapped(t *testing.T) {
	item := libvirt.DomainResourceStats{
		Name: "guest", State: "running", VCPUs: 1,
		CPUTimeNanos: 1<<64 - 1, BlockReadBytes: 1<<64 - 2,
		BlockWriteBytes: 9, NetRxBytes: 1<<64 - 3, NetTxBytes: 4,
	}
	got := metricSampleFromStats("host", item, nil, time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC))
	if got.CPUTimeNs != 0 || got.DiskReadBps != 0 || got.DiskWriteBps != 9 || got.NetRxBytes != 0 || got.NetTxBytes != 4 {
		t.Fatalf("wrapped counters = %+v", got)
	}
	if vmMetricInterval != time.Minute {
		t.Fatalf("sample interval = %s", vmMetricInterval)
	}
}
