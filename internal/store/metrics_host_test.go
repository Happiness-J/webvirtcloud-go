package store

import (
	"context"
	"testing"
	"time"
)

func TestListHostMetricSamplesCapsAndOrders(t *testing.T) {
	db := newTestStore(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	host := createTestHost(t, db)
	other := createTestHost(t, db)
	base := time.Now().UTC().Add(-2 * time.Hour).Truncate(time.Second)
	cpu := 12.5
	mem := 40.0
	samples := []MetricSample{
		{HostID: host.ID, VMName: "zeta", CPUPercent: &cpu, MemoryPercent: &mem, DiskReadBps: 100, DiskWriteBps: 50, NetRxBytes: 1000, NetTxBytes: 200, CPUTimeNs: 10, SampledAt: base},
		{HostID: host.ID, VMName: "alpha", CPUPercent: &cpu, MemoryPercent: &mem, DiskReadBps: 200, DiskWriteBps: 80, NetRxBytes: 2000, NetTxBytes: 400, CPUTimeNs: 20, SampledAt: base},
		{HostID: host.ID, VMName: "alpha", CPUPercent: &cpu, MemoryPercent: &mem, DiskReadBps: 300, DiskWriteBps: 90, NetRxBytes: 3000, NetTxBytes: 500, CPUTimeNs: 30, SampledAt: base.Add(time.Minute)},
		{HostID: other.ID, VMName: "alpha", CPUPercent: &cpu, SampledAt: base.Add(time.Minute)},
		{HostID: host.ID, VMName: "old", CPUPercent: &cpu, SampledAt: base.Add(-time.Minute)},
	}
	for _, sample := range samples {
		if err := db.AddMetricSample(ctx, sample); err != nil {
			t.Fatal(err)
		}
	}
	got, err := db.ListHostMetricSamples(ctx, host.ID, base, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].VMName != "alpha" || got[1].VMName != "zeta" || got[0].SampledAt.Unix() != base.Unix() {
		t.Fatalf("capped order = %+v", got)
	}
	all, err := db.ListHostMetricSamples(ctx, host.ID, base, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 || all[2].VMName != "alpha" || all[2].DiskReadBps != 300 {
		t.Fatalf("window = %+v", all)
	}
}

func TestListRecentMetricSamplesBatchesHosts(t *testing.T) {
	db := newTestStore(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	host := createTestHost(t, db)
	other := createTestHost(t, db)
	skipped := createTestHost(t, db)
	base := time.Now().UTC().Add(-30 * time.Minute).Truncate(time.Second)
	cpu, mem := 8.0, 20.0
	samples := []MetricSample{
		{HostID: host.ID, VMName: "beta", CPUPercent: &cpu, MemoryPercent: &mem, DiskReadBps: 10, NetRxBytes: 100, CPUTimeNs: 1, SampledAt: base.Add(time.Minute)},
		{HostID: other.ID, VMName: "alpha", CPUPercent: &cpu, MemoryPercent: &mem, DiskReadBps: 20, NetRxBytes: 200, CPUTimeNs: 2, SampledAt: base},
		{HostID: skipped.ID, VMName: "hidden", CPUPercent: &cpu, SampledAt: base},
		{HostID: host.ID, VMName: "old", CPUPercent: &cpu, SampledAt: base.Add(-2 * time.Hour)},
	}
	for _, sample := range samples {
		if err := db.AddMetricSample(ctx, sample); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := db.ListRecentMetricSamples(ctx, nil, base, 10); err != nil || got != nil {
		t.Fatalf("empty hosts = %+v %v", got, err)
	}
	got, err := db.ListRecentMetricSamples(ctx, []string{host.ID, other.ID}, base, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].HostID != other.ID || got[0].VMName != "alpha" {
		t.Fatalf("cap = %+v", got)
	}
	all, err := db.ListRecentMetricSamples(ctx, []string{host.ID, other.ID}, base, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 || all[0].VMName != "alpha" || all[1].VMName != "beta" || all[1].DiskReadBps != 10 {
		t.Fatalf("window = %+v", all)
	}
}
