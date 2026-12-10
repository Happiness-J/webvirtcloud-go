package web

import (
	"strings"
	"testing"
	"time"

	"webvirtcloud-go/internal/cluster"
	"webvirtcloud-go/internal/store"
)

func TestPlacementSuggestionPicksLowerLoad(t *testing.T) {
	hosts := []store.Host{{ID: "a", Name: "busy", Enabled: true}, {ID: "b", Name: "idle", Enabled: true}}
	health := map[string]store.HostHealth{
		"a": {HostID: "a", Reachable: true, CPUPercent: 80, MemPercent: 70, RunningVMs: 4, CheckedAt: time.Now()},
		"b": {HostID: "b", Reachable: true, CPUPercent: 10, MemPercent: 20, RunningVMs: 1, CheckedAt: time.Now()},
	}
	got := placementSuggestion(hosts, health, cluster.PolicyBalanced)
	if got.HostID != "b" || got.URI != "" || got.Reason == "" {
		t.Fatalf("suggestion = %#v", got)
	}
}

func TestClusterPagePunctuatesPlacementReason(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "cluster", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Suggestion": placementSuggestion([]store.Host{{ID: "b", Name: "idle", Enabled: true}}, map[string]store.HostHealth{
			"b": {HostID: "b", Reachable: true, CPUPercent: 10, MemPercent: 20, RunningVMs: 1, CheckedAt: time.Now()},
		}, cluster.PolicyBalanced),
	}}
	var rendered strings.Builder
	if err := templates["cluster"].ExecuteTemplate(&rendered, "content", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, "余量最大。确认目标后") {
		t.Fatal("placement reason was not separated from the confirmation sentence: " + body)
	}
}
