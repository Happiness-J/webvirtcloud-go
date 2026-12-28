package web

import "testing"

func TestDHCPRangeUpdate(t *testing.T) {
	args, err := dhcpRangeUpdate("lab", "192.0.2.0", "24", "192.0.2.10", "192.0.2.50", "192.0.2.20", "192.0.2.80", "delete", false)
	if err != nil || len(args) != 6 || args[2] != "delete" || args[5] != "--config" || args[4] != "<range start='192.0.2.10' end='192.0.2.50'/>" {
		t.Fatalf("args=%#v err=%v", args, err)
	}
	added, err := dhcpRangeUpdate("lab", "192.0.2.0", "24", "192.0.2.10", "192.0.2.50", "192.0.2.20", "192.0.2.80", "add", true)
	if err != nil || len(added) != 7 || added[2] != "add" || added[6] != "--live" || added[4] != "<range start='192.0.2.20' end='192.0.2.80'/>" {
		t.Fatalf("add=%#v err=%v", added, err)
	}
	if _, err = dhcpRangeUpdate("lab", "192.0.2.5", "24", "192.0.2.10", "192.0.2.50", "192.0.2.20", "192.0.2.80", "delete", false); err == nil {
		t.Fatal("host address accepted as network address")
	}
	if _, err = dhcpRangeUpdate("lab", "192.0.2.0", "24", "192.0.2.10", "192.0.2.50", "192.0.2.10", "192.0.2.50", "delete", false); err == nil {
		t.Fatal("unchanged range accepted")
	}
	if _, err = dhcpRangeUpdate("lab", "192.0.2.0", "24", "192.0.2.10", "192.0.2.50", "198.51.100.20", "198.51.100.80", "add", true); err == nil {
		t.Fatal("range outside network accepted")
	}
}

func TestDHCPHostUpdate(t *testing.T) {
	args, err := dhcpHostUpdate("lab", "192.0.2.0", "24", "52:54:00:AA:BB:CC", "192.0.2.40", false, false)
	if err != nil || args[2] != "add" || args[len(args)-1] != "--config" || args[4] != "<host mac='52:54:00:aa:bb:cc' ip='192.0.2.40'/>" {
		t.Fatalf("args=%#v err=%v", args, err)
	}
	removed, err := dhcpHostUpdate("lab", "192.0.2.0", "24", "52:54:00:aa:bb:cc", "192.0.2.40", true, true)
	if err != nil || removed[2] != "delete" || removed[len(removed)-1] != "--live" {
		t.Fatalf("remove=%#v err=%v", removed, err)
	}
	if _, err = dhcpHostUpdate("lab", "192.0.2.0", "24", "not-a-mac", "192.0.2.40", false, false); err == nil {
		t.Fatal("invalid mac accepted")
	}
	if _, err = dhcpHostUpdate("lab", "192.0.2.0", "24", "52:54:00:aa:bb:cc", "192.0.2.1", false, true); err == nil || err.Error() != "静态地址不能使用网络地址、网关或广播地址" {
		t.Fatal("gateway accepted as a static lease")
	}
}
