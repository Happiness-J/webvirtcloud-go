package web

import (
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestHostCPUPercentUsesNodeUsage(t *testing.T) {
	value, ok := hostCPUPercent(libvirt.HostResourceStats{CPUStats: map[string]string{"usage": "91.5%"}})
	if !ok || value != 91.5 {
		t.Fatalf("usage = %v, %v", value, ok)
	}
	if _, ok := hostCPUPercent(libvirt.HostResourceStats{CPUStats: map[string]string{"user": "10"}}); ok {
		t.Fatal("missing usage was treated as a percentage")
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
