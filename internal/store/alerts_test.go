package store

import (
	"context"
	"testing"
)

func TestAlertRuleValidation(t *testing.T) {
	db := &Store{}
	if err := db.SaveAlertRule(context.Background(), AlertRule{Metric: "cpu", Threshold: 0.5}); err == nil {
		t.Fatal("threshold below one accepted")
	}
	if err := db.SaveAlertRule(context.Background(), AlertRule{Metric: "disk", Threshold: 50}); err == nil {
		t.Fatal("unknown metric accepted")
	}
	if err := db.SaveAlertRule(context.Background(), AlertRule{Metric: "memory", VMName: "web", Threshold: 101}); err == nil {
		t.Fatal("memory threshold above 100 accepted")
	}
}

func TestAlertFiringSurvivesRename(t *testing.T) {
	db := newTestStore(t)
	ctx := context.Background()
	host := createTestHost(t, db)
	if err := db.SaveAlertRule(ctx, AlertRule{HostID: host.ID, VMName: "web-old", Metric: "memory", Threshold: 80, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if err := db.SetAlertFiring(ctx, host.ID, "web-old", "memory", true); err != nil {
		t.Fatal(err)
	}
	if err := db.RenameVMReferences(ctx, host.ID, "web-old", "web-new"); err != nil {
		t.Fatal(err)
	}
	rules, err := db.ListAlertRules(ctx, host.ID)
	if err != nil || len(rules) != 1 || rules[0].VMName != "web-new" || !rules[0].Firing {
		t.Fatalf("rules = %+v, %v", rules, err)
	}
	if err := db.SetAlertFiring(ctx, host.ID, "missing", "memory", false); err == nil {
		t.Fatal("missing rule updated")
	}
}
