package store

import (
	"context"
	"strings"
	"testing"
)

func TestSchedulePowerValidation(t *testing.T) {
	db := &Store{}
	err := db.SaveVMSchedule(context.TODO(), VMSchedule{Kind: "power", IntervalHours: 1, RetainCount: 1, PowerAction: "reboot"})
	if err == nil {
		t.Fatal("reboot accepted")
	}
}

func TestScheduleRejectsIntervalOutsideSQLRange(t *testing.T) {
	db := &Store{}
	for _, hours := range []int{0, 169} {
		err := db.SaveVMSchedule(context.TODO(), VMSchedule{Kind: "snapshot", IntervalHours: hours, RetainCount: 1})
		if err == nil || !strings.Contains(err.Error(), "定时参数超出范围") {
			t.Fatalf("interval %d error = %v", hours, err)
		}
	}
}
