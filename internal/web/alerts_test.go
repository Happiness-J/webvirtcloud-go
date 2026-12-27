package web

import (
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestHostCPUPercentMatchesOperationsSummary(t *testing.T) {
	stats := libvirt.HostResourceStats{CPUStats: map[string]string{"usage": "91.5%", "idle": "67.0"}}
	value, ok := hostCPUPercent(stats)
	if !ok || value != 33 {
		t.Fatalf("usage = %v, %v", value, ok)
	}
	summary := resourceSummary(stats.CPUStats, nil)
	if summary[0].Value != "33.0%" {
		t.Fatalf("operations summary = %#v", summary)
	}
	if _, ok := hostCPUPercent(libvirt.HostResourceStats{CPUStats: map[string]string{"usage": "91.5%"}}); ok {
		t.Fatal("usage without idle was treated as the operations CPU percent")
	}
	if _, ok := hostCPUPercent(libvirt.HostResourceStats{CPUStats: map[string]string{"user": "10"}}); ok {
		t.Fatal("missing idle was treated as a percentage")
	}
}

func TestAlertMetricValueSkipsCPUAndUnreadMemory(t *testing.T) {
	item := libvirt.DomainResourceStats{Name: "web", BalloonAvailable: 1000, BalloonUnused: 100, BalloonMaximum: 2000}
	memory, ok := alertMetricValue(store.AlertRule{Metric: "memory"}, item)
	if !ok || memory != 45 {
		t.Fatalf("memory = %v, %v", memory, ok)
	}
	if _, ok := alertMetricValue(store.AlertRule{Metric: "cpu"}, item); ok {
		t.Fatal("domain cpu time was treated as a percentage")
	}
	if _, ok := alertMetricValue(store.AlertRule{Metric: "memory"}, libvirt.DomainResourceStats{BalloonMaximum: 2000}); ok {
		t.Fatal("unreported guest memory produced a value")
	}
}

func TestAlertThresholdRange(t *testing.T) {
	if validAlertThreshold(0.5) || validAlertThreshold(100.1) {
		t.Fatal("threshold outside 1 to 100 accepted")
	}
	if !validAlertThreshold(1) || !validAlertThreshold(100) {
		t.Fatal("boundary threshold rejected")
	}
}

func TestAlertEdgesNotifyOnceAndRecover(t *testing.T) {
	edges := &alertEdges{}
	var actions []string
	send := func(action string, _ map[string]any) { actions = append(actions, action) }
	detail := map[string]any{"metric": "cpu"}
	edges.notify(send, "host|cpu", alertAction(true), detail, true, false, false)
	edges.notify(send, "host|cpu", alertAction(true), detail, true, true, true)
	edges.notify(send, "host|cpu", alertAction(false), detail, false, true, true)
	edges.notify(send, "host|cpu", alertAction(false), detail, false, true, false)
	if len(actions) != 2 || actions[0] != "resource.threshold" || actions[1] != "resource.recovered" {
		t.Fatalf("actions = %#v", actions)
	}
}

func TestAlertEdgesRestartKeepsStoredBreach(t *testing.T) {
	edges := &alertEdges{}
	var actions []string
	send := func(action string, _ map[string]any) { actions = append(actions, action) }
	detail := map[string]any{"metric": "memory"}
	edges.notify(send, "host|web|memory", alertAction(true), detail, true, true, true)
	edges.notify(send, "host|web|memory", alertAction(false), detail, false, true, true)
	fresh := &alertEdges{}
	fresh.notify(send, "host|other|memory", alertAction(false), detail, false, false, false)
	if len(actions) != 1 || actions[0] != "resource.recovered" {
		t.Fatalf("actions = %#v", actions)
	}
}
