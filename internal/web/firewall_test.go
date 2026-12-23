package web

import (
	"strings"
	"testing"
)

func TestFirewallArgs(t *testing.T) {
	args, err := firewallArgs("web-01", "52:54:00:11:22:33", true)
	if err != nil || strings.Join(args, " ") != "web-01 --edit mac=52:54:00:11:22:33 --network filterref.filter=clean-traffic" {
		t.Fatalf("args=%#v err=%v", args, err)
	}
	plain, err := firewallArgs("web-01", "52:54:00:11:22:33", false)
	if err != nil || !strings.Contains(strings.Join(plain, " "), "filterref.filter=allow-dhcp") {
		t.Fatalf("plain=%#v err=%v", plain, err)
	}
	if _, err = firewallArgs("web-01", "bad", false); err == nil {
		t.Fatal("bad MAC accepted")
	}
}
