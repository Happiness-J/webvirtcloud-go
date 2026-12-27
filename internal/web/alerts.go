package web

import (
	"context"
	"sync"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
	"webvirtcloud-go/internal/webhook"
)

// alertEdges remembers which threshold is currently breached. A notification
// is sent only when a reading crosses into or out of the breach, so a probe
// that stays high does not repeat the webhook and a recovery is explicit.
type alertEdges struct {
	mu     sync.Mutex
	firing map[string]bool
}

func (e *alertEdges) notify(send func(string, map[string]any), key, action string, detail map[string]any, breach bool) {
	if e == nil {
		return
	}
	e.mu.Lock()
	if e.firing == nil {
		e.firing = map[string]bool{}
	}
	was := e.firing[key]
	e.firing[key] = breach
	e.mu.Unlock()
	if breach == was {
		return
	}
	send(action, detail)
}

func (s *Server) evaluateAlerts(ctx context.Context, host store.Host) {
	if s.hooks == nil || !s.hooks.Enabled() || s.alertEdges == nil {
		return
	}
	rules, err := s.db.ListAlertRules(ctx, host.ID)
	if err != nil || len(rules) == 0 {
		return
	}
	stats, statsErr := s.libvirt.DomainStats(ctx, host.ID)
	var hostCPU float64
	hostCPUKnown := false
	hostCPUOK := false
	send := func(vm, action string, detail map[string]any) {
		s.hooks.Send(webhook.Event{Action: action, HostID: host.ID, VM: vm, Detail: detail})
	}
	for _, rule := range rules {
		if rule.Metric == "cpu" && rule.VMName == "" {
			if !hostCPUKnown {
				hostCPU, hostCPUOK = hostCPUPercent(s.libvirt.HostResourceStats(ctx, host.ID))
				hostCPUKnown = true
			}
			if !hostCPUOK {
				continue
			}
			s.alertEdges.notify(func(action string, detail map[string]any) { send("", action, detail) },
				host.ID+"|cpu", alertAction(hostCPU >= rule.Threshold),
				map[string]any{"metric": rule.Metric, "value": hostCPU, "threshold": rule.Threshold}, hostCPU >= rule.Threshold)
			continue
		}
		if rule.Metric != "memory" || statsErr != nil {
			continue
		}
		for _, item := range stats {
			if rule.VMName != "" && rule.VMName != item.Name {
				continue
			}
			value, ok := alertMetricValue(rule, item)
			if !ok {
				continue
			}
			vm := item.Name
			s.alertEdges.notify(func(action string, detail map[string]any) { send(vm, action, detail) },
				host.ID+"|"+item.Name+"|memory", alertAction(value >= rule.Threshold),
				map[string]any{"metric": rule.Metric, "value": value, "threshold": rule.Threshold}, value >= rule.Threshold)
		}
	}
}

func alertAction(breach bool) string {
	if breach {
		return "resource.threshold"
	}
	return "resource.recovered"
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
