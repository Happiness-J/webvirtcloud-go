package web

import (
	"net/http/httptest"
	"strings"
	"testing"

	"time"
	"webvirtcloud-go/internal/store"
)

func TestAuditDateFilter(t *testing.T) {
	request := httptest.NewRequest("GET", "/audit?since=2026-01-02&until=2026-01-03&host=host&vm=web&actor=auditor", nil)
	server := &Server{}
	filter, ok := server.auditFilter(httptest.NewRecorder(), request)
	if !ok {
		t.Fatal("filter rejected")
	}
	if filter.HostID != "host" || filter.VMName != "web" || filter.Actor != "auditor" {
		t.Fatalf("identity = %#v", filter)
	}
	if !auditFilterActive(filter) {
		t.Fatal("active filter reported inactive")
	}
	if auditFilterActive(store.AuditFilter{}) {
		t.Fatal("empty filter reported active")
	}
	if filter.Since.Format("2006-01-02") != "2026-01-02" || !filter.Until.Equal(filter.Since.Add(48*time.Hour)) {
		t.Fatalf("range = %s %s", filter.Since, filter.Until)
	}
	if filter.Since.Location() != time.Local {
		t.Fatalf("since location = %s, want local", filter.Since.Location())
	}
	url := auditURL("/audit/export", filter, 0)
	for _, part := range []string{"since=2026-01-02", "until=2026-01-03", "host=host", "vm=web", "actor=auditor"} {
		if !strings.Contains(url, part) {
			t.Fatalf("url %s missing %s", url, part)
		}
	}
}

func TestCSVSafeCell(t *testing.T) {
	if got := csvSafeCell("=1+1"); got != "'=1+1" {
		t.Fatalf("formula = %q", got)
	}
	if got := csvSafeCell("\t=cmd|'calc'"); !strings.HasPrefix(got, "'=") {
		t.Fatalf("tab prefix = %q", got)
	}
	if got := csvSafeCell("web-01"); got != "web-01" {
		t.Fatalf("plain = %q", got)
	}
}
