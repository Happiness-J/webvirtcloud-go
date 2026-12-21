package web

import (
	"context"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
	"webvirtcloud-go/internal/webhook"
)

func (s *Server) evaluateAlerts(ctx context.Context, host store.Host) {
	if s.hooks == nil || !s.hooks.Enabled() {
		return
	}
	rules, err := s.db.ListAlertRules(ctx, host.ID)
	if err != nil || len(rules) == 0 {
		return
	}
	stats, err := s.libvirt.DomainStats(ctx, host.ID)
	if err != nil {
		return
	}
	var hostCPU float64
	hostCPUKnown := false
	hostCPUOK := false
	for _, rule := range rules {
		if rule.Metric == "cpu" && rule.VMName == "" {
			if !hostCPUKnown {
				hostCPU, hostCPUOK = hostCPUPercent(s.libvirt.HostResourceStats(ctx, host.ID))
				hostCPUKnown = true
			}
			if hostCPUOK && hostCPU >= rule.Threshold {
				s.hooks.Send(webhook.Event{Action: "resource.threshold", HostID: host.ID, Detail: map[string]any{"metric": rule.Metric, "value": hostCPU, "threshold": rule.Threshold}})
			}
			continue
		}
		for _, item := range stats {
			if rule.VMName != "" && rule.VMName != item.Name {
				continue
			}
			value, ok := alertMetricValue(rule, item)
			if ok && value >= rule.Threshold {
				s.hooks.Send(webhook.Event{Action: "resource.threshold", HostID: host.ID, VM: item.Name, Detail: map[string]any{"metric": rule.Metric, "value": value, "threshold": rule.Threshold}})
			}
		}
	}
}

func alertMetricValue(rule store.AlertRule, item libvirt.DomainResourceStats) (float64, bool) {
	switch rule.Metric {
	case "memory":
		used, ok := guestMemoryUsedKiB(item)
		if !ok {
			return 0, false
		}
		return float64(memoryUsagePercent(used, item.BalloonMaximum)), true
	default:
		return 0, false
	}
}

func hostCPUPercent(stats libvirt.HostResourceStats) (float64, bool) {
	idle, ok := statPercentPresent(stats.CPUStats, "idle")
	if !ok {
		return 0, false
	}
	used := 100 - idle
	if used < 0 {
		used = 0
	}
	if used > 100 {
		used = 100
	}
	return used, true
}
