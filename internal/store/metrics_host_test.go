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
