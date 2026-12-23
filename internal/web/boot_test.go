package web

import "testing"

func TestBootOrderConflictDetectsPerDeviceOrder(t *testing.T) {
	xmlText := `<domain><devices><disk device="disk"><target dev="vda"/><boot order="1"/></disk></devices></domain>`
	if !bootOrderConflict(xmlText) {
		t.Fatal("disk boot order was not treated as a conflict")
	}
	nic := `<domain><devices><interface type="user"><boot order="2"/></interface></devices></domain>`
	if !bootOrderConflict(nic) {
		t.Fatal("NIC boot order was not treated as a conflict")
	}
	if bootOrderConflict(`<domain><os><boot dev="hd"/></os><devices><disk device="disk"><target dev="vda"/></disk></devices></domain>`) {
		t.Fatal("legacy os boot was treated as a per-device order")
	}
	if bootOrderConflict(`<domain><devices><disk device="disk"><target dev="vda"/><boot order=""/></disk></devices></domain>`) {
		t.Fatal("empty boot order was treated as a conflict")
	}
	if bootOrderConflict("<not") {
		t.Fatal("unreadable XML was treated as a conflict")
	}
}

func TestBootOrderArg(t *testing.T) {
	got, err := bootOrderArg("network,hd", "on")
	if err != nil || got != "network,hd,menu=on" {
		t.Fatalf("boot=%q err=%v", got, err)
	}
	if _, err = bootOrderArg("network,network", "off"); err == nil {
		t.Fatal("duplicate order accepted")
	}
	args, err := bootEditArgs("web-01", "hd,cdrom,network", "off")
	if err != nil || len(args) != 4 || args[3] != "hd,cdrom,network,menu=off" {
		t.Fatalf("args=%#v err=%v", args, err)
	}
}
