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
