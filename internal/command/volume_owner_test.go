package command

import (
	"os/user"
	"strconv"
	"testing"
)

func TestVolumeOwnerIDMatchesProcess(t *testing.T) {
	got, err := VolumeOwnerID()
	if err != nil {
		t.Fatal(err)
	}
	current, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	want, err := strconv.Atoi(current.Uid)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("VolumeOwnerID() = %d, want %d", got, want)
	}
	if got < 0 {
		t.Fatalf("VolumeOwnerID() = %d, want a non-negative uid", got)
	}
}
