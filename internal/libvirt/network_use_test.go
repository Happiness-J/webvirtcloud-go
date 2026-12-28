package libvirt

import (
	"context"
	"errors"
	"testing"
)

func TestDomainUsesNetworkIgnoresHostBridge(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type='network'><source network='lab'/></interface>
		<interface type='bridge'><source bridge='lab'/></interface>
		<interface type='network'><source network='other'/></interface>
	</devices></domain>`
	if !DomainUsesNetwork(xmlText, "lab") {
		t.Fatal("network interface was not detected")
	}
	if DomainUsesNetwork(xmlText, "missing") {
		t.Fatal("unattached network was reported in use")
	}
	bridgeOnly := `<domain><devices><interface type='bridge'><source bridge='lab'/></interface></devices></domain>`
	if DomainUsesNetwork(bridgeOnly, "lab") {
		t.Fatal("host bridge was treated as a virtual network")
	}
	if DomainUsesNetwork("<domain>", "lab") {
		t.Fatal("unreadable XML was treated as attached")
	}
	inactive := `<domain><devices><interface type='network'><source network='other'/></interface></devices></domain>`
	live := `<domain><devices><interface type='network'><source network='lab'/></interface></devices></domain>`
	if !DomainUsesNetwork(inactive+"\n"+live, "lab") {
		t.Fatal("live-only interface after the inactive XML was ignored")
	}
}

func TestNetworkUsersKeepsAttachedGuestsAndIgnoresBridges(t *testing.T) {
	domains := []Domain{{Name: "attached"}, {Name: "bridge-only"}, {Name: "other-net"}}
	xmls := map[string]string{
		"attached":    `<domain><devices><interface type="network"><source network="lab"/></interface></devices></domain>`,
		"bridge-only": `<domain><devices><interface type="bridge"><source bridge="lab"/></interface></devices></domain>`,
		"other-net":   `<domain><devices><interface type="network"><source network="other"/></interface></devices></domain>`,
	}
	got, err := networkUsers(context.Background(), "lab", func(context.Context) ([]Domain, error) {
		return domains, nil
	}, func(_ context.Context, name string) (string, error) {
		return xmls[name], nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "attached" {
		t.Fatalf("users = %#v", got)
	}
}

func TestNetworkUsersFailsClosedWhenXMLCannotBeRead(t *testing.T) {
	_, err := networkUsers(context.Background(), "lab", func(context.Context) ([]Domain, error) {
		return []Domain{{Name: "unread"}, {Name: "attached"}}, nil
	}, func(_ context.Context, name string) (string, error) {
		if name == "unread" {
			return "", errors.New("dumpxml failed")
		}
		return `<domain><devices><interface type="network"><source network="lab"/></interface></devices></domain>`, nil
	})
	if err == nil {
		t.Fatal("unreadable domain was treated as detached")
	}
}

func TestNetworkUsersRejectsInvalidName(t *testing.T) {
	if _, err := networkUsers(context.Background(), "../lab", func(context.Context) ([]Domain, error) {
		t.Fatal("domains were listed for an invalid network name")
		return nil, nil
	}, nil); err == nil {
		t.Fatal("invalid network name was accepted")
	}
}

func TestNetworkUsersFailsClosedWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := networkUsers(ctx, "lab", func(context.Context) ([]Domain, error) {
		return []Domain{{Name: "one"}, {Name: "two"}}, nil
	}, func(context.Context, string) (string, error) {
		t.Fatal("domain XML was read after cancellation")
		return "", nil
	})
	if err == nil {
		t.Fatal("cancelled check was treated as unused")
	}
}
