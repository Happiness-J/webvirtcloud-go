package web

import "testing"

func TestParseHostTopology(t *testing.T) {
	xmlText := `<capabilities><host><topology><cells num="2"><cell id="0"><cpus num="2"><cpu id="0"/><cpu id="1"/></cpus></cell><cell id="1"><cpus num="2"><cpu id="2"/><cpu id="3"/></cpus></cell></cells></topology></host></capabilities>`
	got := parseHostTopology(xmlText)
	if got.Nodes != "0, 1" || got.CPUs != "0-3" {
		t.Fatalf("topology = %#v", got)
	}
	missing := parseHostTopology("<capabilities></capabilities>")
	if missing.Nodes != "未读取到拓扑" || missing.CPUs != "未读取到拓扑" {
		t.Fatalf("missing = %#v", missing)
	}
}

func TestPlacementCPUSetRejectsBrokenRanges(t *testing.T) {
	for _, value := range []string{"0", "0-3", "0,1", "0-3,8", "00"} {
		args, err := placementArgs("cpu-pin", "vm1", value)
		if err != nil || len(args) != 5 || args[3] != value {
			t.Fatalf("usable set %q args=%v err=%v", value, args, err)
		}
	}
	for _, value := range []string{"", "1-", "-1", ",1", "1,,2", "1-2-3", "1.2", "all", "^0", "1 2"} {
		if _, err := placementArgs("numa-bind", "vm1", value); err == nil {
			t.Fatalf("broken set %q was queued", value)
		}
	}
	long := "12345678901"
	if _, err := placementArgs("cpu-pin", "vm1", long); err == nil {
		t.Fatal("an oversized CPU number was queued")
	}
}
