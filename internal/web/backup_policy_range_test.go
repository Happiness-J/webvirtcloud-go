package web

import "testing"

func TestBackupPolicyRangeRejectsOutOfBounds(t *testing.T) {
	if err := backupPolicyRangeError(24, 7); err != nil {
		t.Fatalf("default policy rejected: %v", err)
	}
	if err := backupPolicyRangeError(1, 1); err != nil {
		t.Fatalf("lower bound rejected: %v", err)
	}
	if err := backupPolicyRangeError(168, 100); err != nil {
		t.Fatalf("upper bound rejected: %v", err)
	}
	for _, item := range []struct{ interval, retain int }{
		{0, 7}, {169, 7}, {-1, 7}, {24, 0}, {24, 101}, {24, -3},
	} {
		err := backupPolicyRangeError(item.interval, item.retain)
		if err == nil || err.Error() != "备份周期须在 1 到 168 小时，保留数量须在 1 到 100" {
			t.Fatalf("interval=%d retain=%d error=%v", item.interval, item.retain, err)
		}
	}
}
