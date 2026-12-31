package web

import (
	"strings"
	"testing"
	"time"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestVMSparklinesFromKeepsMeasuredSeriesOnly(t *testing.T) {
	base := time.Date(2026, 12, 31, 1, 0, 0, 0, time.UTC)
	cpu, memory := 25.0, 40.0
	got := vmSparklinesFrom([]store.MetricSample{
		{HostID: "host", VMName: "web", CPUPercent: &cpu, MemoryPercent: &memory, CPUTimeNs: 1_000_000_000, SampledAt: base},
		{HostID: "host", VMName: "web", CPUPercent: &cpu, MemoryPercent: &memory, CPUTimeNs: 2_000_000_000, SampledAt: base.Add(time.Minute)},
		{HostID: "host", VMName: "idle", CPUTimeNs: 0, SampledAt: base},
	})
	web := got["host/web"]
	if web.CPU == "" || web.Memory == "" || !strings.Contains(web.CPU, " ") || !strings.Contains(web.Memory, " ") {
		t.Fatalf("measured series = %#v", web)
	}
	if got["host/idle"].CPU != "" || got["host/idle"].Memory != "" {
		t.Fatalf("unmeasured series = %#v", got["host/idle"])
	}
	if len(vmSparklinesFrom(nil)) != 0 {
		t.Fatal("empty samples invented a series")
	}
}

func TestVMListRendersInlineSparklines(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vms", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Groups": []vmGroup{{Host: store.Host{ID: "host", Name: "compute"}, Domains: []libvirt.Domain{
			{Name: "web", State: "running"},
			{Name: "quiet", State: "shut off"},
		}}},
		"Sparklines": map[string]vmSparkline{
			"host/web": {CPU: "4,18 116,8", Memory: "4,16 116,10"},
		},
		"Unbacked": map[string]bool{}, "NoAgent": map[string]bool{}, "NoAddress": map[string]bool{},
		"NoCurrent": map[string]bool{}, "BootMenu": map[string]bool{}, "EmptyCDROM": map[string]bool{},
		"NoMemory": map[string]bool{}, "NoWatchdog": map[string]bool{}, "NoNUMA": map[string]bool{},
		"NoRNG": map[string]bool{}, "CrashNoRestart": map[string]bool{}, "NoPanic": map[string]bool{},
		"PoweroffNoRestart": map[string]bool{}, "RebootNoRestart": map[string]bool{}, "LockNoRestart": map[string]bool{},
		"Exposed": map[string]bool{},
	}}
	var rendered strings.Builder
	if err := templates["vms"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"近 1 小时 CPU", "近 1 小时内存", "4,18 116,8", "4,16 116,10", `class="vm-name"`, "compute"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
	if strings.Count(body, "暂无采样") != 2 {
		t.Fatalf("quiet row should show two empty sparklines, body count=%d", strings.Count(body, "暂无采样"))
	}
}
