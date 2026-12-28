package store

import "testing"

func TestValidBackupTarget(t *testing.T) {
	if err := ValidBackupTarget("local", ""); err != nil {
		t.Fatal(err)
	}
	if err := ValidBackupTarget("nfs", "nas:/exports/backups"); err != nil {
		t.Fatal(err)
	}
	if err := ValidBackupTarget("s3", "s3://backups/vm"); err != nil {
		t.Fatal(err)
	}
	for _, item := range [][2]string{
		{"nfs", "../x"},
		{"nfs", ":/exports/backups"},
		{"nfs", "169.254.1.1:/exports/backups"},
		{"s3", "http://bucket"},
		{"local", "secret"},
		{"file", "/tmp"},
		{"s3", "s3://key:secret@bucket/vm"},
		{"s3", "s3://bucket/vm?X-Amz-Signature=abc"},
	} {
		if err := ValidBackupTarget(item[0], item[1]); err == nil {
			t.Fatalf("accepted %v", item)
		}
	}
}
