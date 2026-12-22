package jobs

import (
	"context"
	"strings"
	"time"

	"webvirtcloud-go/internal/command"
	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

const vmMetricInterval = time.Minute

func (w *Worker) sampleVMMetrics(ctx context.Context) {
	hosts, err := w.store.ListHosts(ctx)
	if err != nil {
		w.log.Warn("list hosts for vm metrics", "error", err)
		return
	}
	for _, host := range hosts {
		if !host.Enabled || ctx.Err() != nil {
			continue
		}
		w.sampleHostVMMetrics(ctx, host)
	}
}

func (w *Worker) sampleHostVMMetrics(ctx context.Context, host store.Host) {
	uri, err := w.cipher.OpenFor("host:"+host.ID, host.URICiphertext)
	if err != nil {
		return
	}
	target, err := command.ResolveTarget(strings.TrimSpace(uri))
	if err != nil {
		return
	}
	probeCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	result, err := w.runner.Run(probeCtx, target.Request("virsh", []string{"domstats", "--state", "--cpu-total", "--balloon", "--block", "--interface"}, "", true, 8*time.Second))
	if err != nil {
		w.log.Warn("sample vm metrics", "host_id", host.ID, "error", err)
		return
	}
	now := time.Now()
	for _, item := range libvirt.ParseDomainStats(result.Stdout) {
		if item.State != "running" {
			continue
		}
		previous, err := w.store.LatestMetricSample(ctx, host.ID, item.Name)
		if err != nil {
			w.log.Warn("read previous vm metric", "host_id", host.ID, "vm", item.Name, "error", err)
			continue
		}
		sample := metricSampleFromStats(host.ID, item, previous, now)
		if err := w.store.AddMetricSample(ctx, sample); err != nil && ctx.Err() == nil {
			w.log.Warn("record vm metric", "host_id", host.ID, "vm", item.Name, "error", err)
		}
	}
}

func metricSampleFromStats(hostID string, item libvirt.DomainResourceStats, previous *store.MetricSample, now time.Time) store.MetricSample {
	sample := store.MetricSample{
		HostID: hostID, VMName: item.Name, SampledAt: now,
		MemoryPercent: metricMemoryPercent(item),
		DiskReadBps:   int64(item.BlockReadBytes), DiskWriteBps: int64(item.BlockWriteBytes),
		NetRxBytes: int64(item.NetRxBytes), NetTxBytes: int64(item.NetTxBytes),
		CPUTimeNs: int64(item.CPUTimeNanos),
	}
	if previous == nil {
		return sample
	}
	elapsed := now.Sub(previous.SampledAt).Seconds()
	if elapsed <= 0 {
		return sample
	}
	if item.CPUTimeNanos >= uint64(previous.CPUTimeNs) {
		vcpus := item.VCPUs
		if vcpus < 1 {
			vcpus = 1
		}
		percent := float64(item.CPUTimeNanos-uint64(previous.CPUTimeNs)) / (elapsed * 1e9) * 100 / float64(vcpus)
		if percent < 0 {
			percent = 0
		}
		if percent > 100 {
			percent = 100
		}
		sample.CPUPercent = percent
	}
	return sample
}

func metricMemoryPercent(item libvirt.DomainResourceStats) float64 {
	if item.BalloonAvailable > 0 && item.BalloonUnused <= item.BalloonAvailable && item.BalloonMaximum > 0 {
		used := item.BalloonAvailable - item.BalloonUnused
		percent := float64(used) * 100 / float64(item.BalloonMaximum)
		if percent > 100 {
			return 100
		}
		return percent
	}
	if item.BalloonRSS > 0 && item.BalloonMaximum > 0 {
		percent := float64(item.BalloonRSS) * 100 / float64(item.BalloonMaximum)
		if percent > 100 {
			return 100
		}
		return percent
	}
	return 0
}
