package cluster

import (
	"math"
	"strings"
	"testing"
)

func hosts() []Host {
	return []Host{
		{ID: "a", Name: "alpha", URI: "qemu+ssh://alpha/system", Enabled: true, Reachable: true, CPUPercent: 80, MemPercent: 70, RunningVMs: 8},
		{ID: "b", Name: "beta", URI: "qemu+ssh://beta/system", Enabled: true, Reachable: true, CPUPercent: 20, MemPercent: 30, RunningVMs: 2},
		{ID: "c", Name: "gamma", URI: "qemu+tls://gamma/system", Enabled: true, Reachable: false, CPUPercent: 1, MemPercent: 1, RunningVMs: 0},
		{ID: "d", Name: "delta", URI: "qemu+ssh://delta/system", Enabled: true, Maintenance: true, Reachable: true, CPUPercent: 5, MemPercent: 5, RunningVMs: 0},
		{ID: "e", Name: "local", URI: "qemu:///system", Enabled: true, Reachable: true, CPUPercent: 1, MemPercent: 1, RunningVMs: 0},
	}
}

func TestBalancedSkipsUnusableHosts(t *testing.T) {
	decision, err := Place(hosts(), Request{VMName: "web", SourceHostID: "a", Policy: PolicyBalanced, RequireShared: true})
	if err != nil {
		t.Fatal(err)
	}
	if decision.HostID != "b" {
		t.Fatalf("got %s, want beta", decision.HostName)
	}
}

func TestSpreadPrefersFewerVMs(t *testing.T) {
	items := hosts()
	items = append(items, Host{ID: "f", Name: "idle", URI: "qemu+ssh://idle/system", Enabled: true, Reachable: true, CPUPercent: 40, MemPercent: 40, RunningVMs: 0})
	decision, err := Place(items, Request{SourceHostID: "a", Policy: PolicySpread})
	if err != nil {
		t.Fatal(err)
	}
	if decision.HostID != "f" {
		t.Fatalf("got %s", decision.HostName)
	}
}

func TestPackPrefersExistingLoad(t *testing.T) {
	decision, err := Place(hosts(), Request{SourceHostID: "missing", Policy: PolicyPack})
	if err != nil {
		t.Fatal(err)
	}
	if decision.HostID != "a" {
		t.Fatalf("got %s, want the busier host", decision.HostName)
	}
}

func TestNoCandidate(t *testing.T) {
	_, err := Place(hosts(), Request{SourceHostID: "b", Policy: "custom"})
	if err == nil {
		t.Fatal("invalid policy accepted")
	}
	_, err = Place([]Host{{ID: "a", Enabled: true, Reachable: true, URI: "qemu+ssh://a/system"}}, Request{SourceHostID: "a", Policy: PolicyBalanced})
	if err == nil {
		t.Fatal("source host accepted as its own target")
	}
}

func TestBalancedTieBreaksByName(t *testing.T) {
	items := []Host{
		{ID: "z", Name: "zeta", URI: "qemu+ssh://zeta/system", Enabled: true, Reachable: true, CPUPercent: 10, MemPercent: 10, RunningVMs: 1},
		{ID: "m", Name: "mu", URI: "qemu+tls://mu/system", Enabled: true, Reachable: true, CPUPercent: 10, MemPercent: 10, RunningVMs: 1},
	}
	decision, err := Place(items, Request{Policy: PolicyBalanced})
	if err != nil {
		t.Fatal(err)
	}
	if decision.HostName != "mu" {
		t.Fatalf("got %s, want the name-stable host", decision.HostName)
	}
	reversed := []Host{items[1], items[0]}
	again, err := Place(reversed, Request{Policy: PolicyBalanced})
	if err != nil {
		t.Fatal(err)
	}
	if again.HostID != decision.HostID {
		t.Fatalf("order changed the choice: %s then %s", decision.HostName, again.HostName)
	}
}

func TestRecoveredLowLoadWinsTie(t *testing.T) {
	items := []Host{
		{ID: "steady", Name: "steady", URI: "qemu+ssh://steady/system", Enabled: true, Reachable: true, CPUPercent: 10, MemPercent: 10, RunningVMs: 1},
		{ID: "back", Name: "zeta", URI: "qemu+ssh://zeta/system", Enabled: true, Reachable: true, CPUPercent: 10, MemPercent: 10, RunningVMs: 1, Recovered: true},
	}
	decision, err := Place(items, Request{Policy: PolicyBalanced})
	if err != nil {
		t.Fatal(err)
	}
	if decision.HostID != "back" || !strings.Contains(decision.Reason, "刚恢复") {
		t.Fatalf("decision = %#v", decision)
	}
}

func TestRecoveredDoesNotOutrankBetterFit(t *testing.T) {
	idle := Host{ID: "idle", Name: "idle", URI: "qemu+ssh://idle/system", Enabled: true, Reachable: true, CPUPercent: 5, MemPercent: 5, RunningVMs: 0}
	hot := Host{ID: "hot", Name: "hot", URI: "qemu+ssh://hot/system", Enabled: true, Reachable: true, CPUPercent: 89, MemPercent: 89, RunningVMs: 20, Recovered: true}
	for _, policy := range []string{PolicyBalanced, PolicySpread} {
		decision, err := Place([]Host{idle, hot}, Request{Policy: policy})
		if err != nil {
			t.Fatal(err)
		}
		if decision.HostID != "idle" || strings.Contains(decision.Reason, "负载更低") {
			t.Fatalf("%s chose %#v, want the lighter host", policy, decision)
		}
	}
	full := hot
	full.CPUPercent, full.MemPercent = 95, 95
	decision, err := Place([]Host{idle, full}, Request{Policy: PolicyPack})
	if err != nil {
		t.Fatal(err)
	}
	if decision.HostID != "idle" {
		t.Fatalf("pack chose %#v, want the host that is not nearly full", decision)
	}
	decision, err = Place([]Host{idle, hot}, Request{Policy: PolicyPack})
	if err != nil {
		t.Fatal(err)
	}
	if decision.HostID != "hot" || strings.Contains(decision.Reason, "负载更低") {
		t.Fatalf("pack chose %#v, want the busier host that is not nearly full", decision)
	}
}

func TestNonFiniteLoadIsNotACandidate(t *testing.T) {
	items := []Host{
		{ID: "nan", Name: "nan", URI: "qemu+ssh://nan/system", Enabled: true, Reachable: true, CPUPercent: math.NaN(), MemPercent: 1, RunningVMs: 0},
		{ID: "ok", Name: "ok", URI: "qemu+ssh://ok/system", Enabled: true, Reachable: true, CPUPercent: 40, MemPercent: 40, RunningVMs: 2},
	}
	decision, err := Place(items, Request{Policy: PolicyBalanced})
	if err != nil {
		t.Fatal(err)
	}
	if decision.HostID != "ok" {
		t.Fatalf("got %s, want the finite host", decision.HostID)
	}
}
