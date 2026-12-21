package store

import (
	"context"
	"testing"
	"time"
)

func TestWebhookDeliveryRoundTripAndPurge(t *testing.T) {
	db := newTestStore(t)
	ctx := context.Background()
	occurred := time.Date(2026, 12, 21, 5, 0, 0, 0, time.UTC)
	item := WebhookDelivery{
		ID: "whd_test", Action: "auth.login", TargetHost: "127.0.0.1",
		PayloadSHA256: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		Status:        "pending", Attempts: 1, ErrorClass: "http_5xx", StatusCode: 500, OccurredAt: occurred,
		NextAttemptAt: occurred.Add(time.Second),
	}
	if err := db.InsertWebhookDelivery(ctx, item); err != nil {
		t.Fatal(err)
	}
	listed, err := db.ListWebhookDeliveries(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].Action != "auth.login" || listed[0].TargetHost != "127.0.0.1" || listed[0].Attempts != 1 {
		t.Fatalf("listed = %+v", listed)
	}
	due, err := db.ClaimDueWebhookDeliveries(ctx, occurred.Add(2*time.Second), 10)
	if err != nil || len(due) != 1 {
		t.Fatalf("due = %+v err=%v", due, err)
	}
	item.Status = "delivered"
	item.StatusCode = 200
	item.ErrorClass = ""
	item.Attempts = 2
	item.NextAttemptAt = occurred.Add(2 * time.Second)
	if err := db.UpdateWebhookDelivery(ctx, item); err != nil {
		t.Fatal(err)
	}
	got, err := db.GetWebhookDelivery(ctx, item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "delivered" || got.StatusCode != 200 || got.Attempts != 2 || got.ErrorClass != "" {
		t.Fatalf("updated = %+v", got)
	}
	if n, err := db.PurgeOldWebhookDeliveries(ctx, time.Now().Add(time.Minute)); err != nil || n != 1 {
		t.Fatalf("purge = %d %v", n, err)
	}
	if _, err := db.GetWebhookDelivery(ctx, item.ID); err == nil {
		t.Fatal("purged delivery still readable")
	}
}
