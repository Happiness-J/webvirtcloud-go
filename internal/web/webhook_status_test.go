package web

import (
	"strings"
	"testing"
	"time"

	"webvirtcloud-go/internal/store"
)

func TestWebhookStatusCopySeparatesPendingFromAbandoned(t *testing.T) {
	if webhookStatusName("pending") == webhookStatusName("abandoned") || webhookStatusName("failed") == webhookStatusName("abandoned") {
		t.Fatal("pending, failed, and abandoned share a label")
	}
	for _, status := range []string{"pending", "abandoned"} {
		name := webhookStatusName(status)
		note := webhookStatusNote(status)
		if strings.Contains(name, "会补发") || strings.Contains(name+note, "重启后会") {
			t.Fatalf("%s copy promises a retry after restart: %s / %s", status, name, note)
		}
		if !strings.Contains(note, "不会补发") {
			t.Fatalf("%s note does not say the delivery is not resent: %s", status, note)
		}
	}
	if !strings.Contains(webhookStatusNote("abandoned"), "重新触发") {
		t.Fatal("abandoned note does not tell the operator to trigger the event again")
	}
	if !strings.Contains(webhookStatusNote("failed"), "不会再自动投递") {
		t.Fatal("failed note still sounds like a restart abandonment")
	}
	if webhookStatusKnown("nope") || !webhookStatusKnown("abandoned") {
		t.Fatal("status filter accepted an unknown value or rejected abandoned")
	}
}

func TestWebhookStatusCountsAndFilter(t *testing.T) {
	items := []store.WebhookDelivery{
		{Status: "pending"}, {Status: "abandoned"}, {Status: "abandoned"}, {Status: "failed"}, {Status: "delivered"},
	}
	counts := webhookStatusCounts(items)
	got := map[string]int{}
	for _, item := range counts {
		got[item.Status] = item.Count
	}
	if got["pending"] != 1 || got["abandoned"] != 2 || got["failed"] != 1 || got["delivered"] != 1 || got["rejected"] != 0 {
		t.Fatalf("counts = %#v", got)
	}
	filtered := filterWebhookDeliveries(items, "abandoned")
	if len(filtered) != 2 {
		t.Fatalf("abandoned rows = %d", len(filtered))
	}
	if len(filterWebhookDeliveries(items, "")) != len(items) {
		t.Fatal("empty filter dropped rows")
	}
}

func TestWebhookPageExplainsRestartDoesNotResend(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	page := pageData{Title: "Webhook", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Deliveries": []store.WebhookDelivery{
			{Action: "auth.login", TargetHost: "receiver.example", Status: "abandoned", ErrorClass: "abandoned", Attempts: 1, PayloadSHA256: "abc123", UpdatedAt: now},
			{Action: "job.accepted", TargetHost: "receiver.example", Status: "pending", ErrorClass: "http_5xx", Attempts: 1, PayloadSHA256: "def456", UpdatedAt: now},
		},
		"Counts":  webhookStatusCounts([]store.WebhookDelivery{{Status: "abandoned"}, {Status: "pending"}}),
		"Status":  "abandoned",
		"Enabled": true,
		"Signed":  false,
	}}
	var rendered strings.Builder
	if err := templates["webhooks"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{
		"重启未补发", "本进程待重试", "不会补发", "重新触发原事件",
		"原始载荷和密钥不落盘", "重启未补发 1", "本进程待重试 1", "auth.login",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
	if strings.Contains(body, "待重试") && strings.Contains(body, ">待重试<") {
		t.Fatal("page still labels a row as a generic retry")
	}
	if strings.Contains(body, "abc123def") {
		t.Fatal("template joined digests")
	}
}
