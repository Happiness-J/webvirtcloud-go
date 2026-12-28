package web

import (
	"errors"
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMatchAddressUsesJoinsByAddress(t *testing.T) {
	leases := "Expiry Time   MAC address         Protocol  IP address     Hostname\n" +
		"1700000000    52:54:00:11:22:33   ipv4      192.0.2.10/24  web\n" +
		"1700000001    52:54:00:44:55:66   ipv4      192.0.2.11/24  -\n"
	pools := []store.IPPool{{ID: "p1", Name: "lan"}}
	alloc := map[string][]store.IPAllocation{
		"p1": {
			{Address: "192.0.2.10", Owner: "web"},
			{Address: "192.0.2.20", Owner: "db"},
		},
	}
	got := matchAddressUses(leases, pools, alloc)
	if len(got) != 3 {
		t.Fatalf("rows = %#v", got)
	}
	if got[0].Kind != "两边都有" || got[0].Owner != "web" || got[0].Lease != "web" || got[0].Pool != "lan" {
		t.Fatalf("joined = %#v", got[0])
	}
	if got[1].Kind != "只有租约" || got[1].Address != "192.0.2.11" {
		t.Fatalf("lease only = %#v", got[1])
	}
	if got[2].Kind != "只有地址池" || got[2].Owner != "db" {
		t.Fatalf("pool only = %#v", got[2])
	}
}

func TestParseLeaseAddressesSkipsHeader(t *testing.T) {
	got := parseLeaseAddresses("IP address\n192.0.2.10\nnot an address\n")
	if len(got) != 1 || got[0].Address != "192.0.2.10" {
		t.Fatalf("leases = %#v", got)
	}
}

func TestNetworksPageRendersAddressMatch(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	rows := []addressUse{{Address: "192.0.2.10", Lease: "web", Pool: "lan", Owner: "web", Kind: "两边都有"}}
	page := pageData{Title: "networks", CSRF: "csrf", User: &store.User{Role: "viewer"}, Data: map[string]any{
		"Host": store.Host{ID: "host"}, "Networks": nil, "IPPools": []store.IPPool{}, "Allocations": map[string][]store.IPAllocation{},
		"AddressUses": rows,
	}}
	var rendered strings.Builder
	if err := templates["networks"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"租约与地址池", "两边都有", "192.0.2.10", "不会释放"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
}

func TestPresentDHCPLeasesOmitsEmptyHeader(t *testing.T) {
	header := "Expiry Time   MAC address   Protocol   IP address   Hostname   Client ID or DUID\n-----------------------------------------------------------------------------------\n"
	if got := presentDHCPLeases(header, nil); got != "当前没有 DHCP 租约。" {
		t.Fatalf("empty = %q", got)
	}
	row := header + "2026-12-22 02:00:00  52:54:00:00:00:01  ipv4  198.51.100.10/24  guest  01:52:54:00:00:00:01\n"
	got := presentDHCPLeases(row, nil)
	if strings.Contains(got, "Expiry Time") || !strings.Contains(got, "198.51.100.10/24") {
		t.Fatalf("row = %q", got)
	}
	if got := presentDHCPLeases("", errors.New("offline")); got != "无法读取 DHCP 租约，请检查主机连接和 libvirt 日志。" {
		t.Fatalf("error = %q", got)
	}
}

func TestPresentDHCPLeasesOmitsLocalizedHeader(t *testing.T) {
	header := "到期时间   MAC 地址   协议   IP 地址   主机名   客户端 ID 或 DUID\n-----------------------------------------------------------------------------------\n"
	if got := presentDHCPLeases(header, nil); got != "当前没有 DHCP 租约。" {
		t.Fatalf("empty zh = %q", got)
	}
	row := header + "2026-12-22 02:00:00  52:54:00:00:00:01  ipv4  198.51.100.10/24  guest  01:52:54:00:00:00:01\n"
	got := presentDHCPLeases(row, nil)
	if strings.Contains(got, "到期时间") || !strings.Contains(got, "198.51.100.10/24") {
		t.Fatalf("zh row = %q", got)
	}
	english := presentDHCPLeases("Expiry Time   MAC address\n---\n2026-12-22 02:00:00  52:54:00:00:00:01  ipv4  192.0.2.10/24  web\n", nil)
	if strings.Contains(english, "Expiry Time") || !strings.Contains(english, "192.0.2.10/24") {
		t.Fatalf("english row = %q", english)
	}
}
