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
// The stored flag is the edge that survives a process restart.
type alertEdges struct {
	mu     sync.Mutex
	firing map[string]bool
	known  map[string]bool
}

func (e *alertEdges) notify(send func(string, map[string]any), key, action string, detail map[string]any, breach, known, stored bool) {
	if e == nil {
		return
	}
	e.mu.Lock()
	if e.firing == nil {
		e.firing = map[string]bool{}
		e.known = map[string]bool{}
	}
	was, seen := e.firing[key], e.known[key]
	if !seen && known {
		was = stored
	}
	e.known[key] = true
	e.firing[key] = breach
	e.mu.Unlock()
	if seen {
		if breach == was {
			return
		}
	} else if known && breach == stored {
		return
	} else if !known && !breach {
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
			breach := hostCPU >= rule.Threshold
			s.notifyAlert(ctx, host, "", rule, breach, map[string]any{"metric": rule.Metric, "value": hostCPU, "threshold": rule.Threshold}, send)
			continue
		}
		if rule.Metric != "memory" || statsErr != nil || rule.VMName == "" {
			// A memory rule with no guest is not a host reading. Memory
			// percent comes from one guest balloon, and the firing column is
			// one value. Applying that rule to every guest would record the
			// last guest's edge on the empty name and resend the others.
			continue
		}
		for _, item := range stats {
			if rule.VMName != item.Name {
				continue
			}
			value, ok := alertMetricValue(rule, item)
			if !ok {
				continue
			}
			vm := item.Name
			breach := value >= rule.Threshold
			s.notifyAlert(ctx, host, vm, rule, breach, map[string]any{"metric": rule.Metric, "value": value, "threshold": rule.Threshold}, send)
		}
	}
}

func (s *Server) notifyAlert(ctx context.Context, host store.Host, vm string, rule store.AlertRule, breach bool, detail map[string]any, send func(vm, action string, detail map[string]any)) {
	key := host.ID + "|" + vm + "|" + rule.Metric
	s.alertEdges.notify(func(action string, detail map[string]any) {
		if err := s.db.SetAlertFiring(ctx, host.ID, vm, rule.Metric, breach); err != nil {
			s.log.Warn("record alert edge", "host", host.Name, "metric", rule.Metric, "error", err)
			return
		}
		send(vm, action, detail)
	}, key, alertAction(breach), detail, breach, true, rule.Firing)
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
