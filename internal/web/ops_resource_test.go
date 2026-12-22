package web

import (
	"strings"
	"testing"
)

func TestVMResourceArgsRejectsMemoryAboveMaximum(t *testing.T) {
	_, _, err := vmResourceArgs("memory", "web", "live", "2G", "running", "1", 1, true, 1024*1024, true)
	if err == nil || !strings.Contains(err.Error(), "最大内存") || !strings.Contains(err.Error(), "关机") {
		t.Fatalf("error = %v", err)
	}
	_, _, err = vmResourceArgs("memory", "web", "live", "2G", "running", "1", 1, true, 0, false)
	if err == nil || !strings.Contains(err.Error(), "无法读取") || !strings.Contains(err.Error(), "拒绝") {
		t.Fatalf("unknown maximum error = %v", err)
	}
	args, _, err := vmResourceArgs("memory", "web", "config", "1G", "shut off", "1", 1, true, 2*1024*1024, true)
	if err != nil || strings.Join(args, " ") != "setmem web 1048576 --config" {
		t.Fatalf("args=%v err=%v", args, err)
	}
}

func TestParseMemoryKiB(t *testing.T) {
	if got := parseMemoryKiB("2097152 KiB"); got != 2097152 {
		t.Fatalf("KiB = %d", got)
	}
	if got := parseMemoryKiB("2147483648 bytes"); got != 2097152 {
		t.Fatalf("bytes = %d", got)
	}
	if got := parseMemoryKiB("2 GiB"); got != 2*1024*1024 {
		t.Fatalf("GiB = %d", got)
	}
	if parseMemoryKiB("") != 0 || parseMemoryKiB("nope") != 0 {
		t.Fatal("invalid memory parsed as known")
	}
}
