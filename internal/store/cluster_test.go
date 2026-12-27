package store

import (
	"context"
	"math"
	"testing"
)

func TestClusterPolicyValidation(t *testing.T) {
	db := &Store{}
	if err := db.SaveClusterPolicy(context.TODO(), ClusterPolicy{Policy: "random", FailAfter: 3}); err == nil {
		t.Fatal("unknown policy accepted")
	}
	if err := db.SaveClusterPolicy(context.TODO(), ClusterPolicy{Policy: "balanced", FailAfter: 1}); err == nil {
		t.Fatal("fail-after below two accepted")
	}
}

func TestHostHealthRange(t *testing.T) {
	db := &Store{}
	if err := db.RecordHostHealth(context.TODO(), HostHealth{CPUPercent: 120}); err == nil {
		t.Fatal("cpu over 100 accepted")
	}
	if err := db.RecordHostHealth(context.TODO(), HostHealth{CPUPercent: math.NaN()}); err == nil {
		t.Fatal("non-finite cpu accepted")
	}
	if err := db.RecordHostCapacity(context.TODO(), HostCapacitySample{HostID: "host", CPUPercent: math.Inf(1)}); err == nil {
		t.Fatal("non-finite capacity accepted")
	}
}

func TestHostHealthFailureCap(t *testing.T) {
	db := &Store{}
	if err := db.RecordHostHealth(context.TODO(), HostHealth{Failures: MaxHostHealthFailures + 1}); err == nil {
		t.Fatal("failure count above the cap accepted")
	}
	if err := db.RecordHostHealth(context.TODO(), HostHealth{Failures: -1}); err == nil {
		t.Fatal("negative failure count accepted")
	}
}
