package store

import (
	"context"
	"net/netip"
	"testing"
)

func TestPrefixContainsUsableAddress(t *testing.T) {
	prefix := netip.MustParsePrefix("192.0.2.0/30")
	first := prefix.Addr().Next()
	if !prefix.Contains(first) || first.String() == prefix.Addr().String() {
		t.Fatalf("first usable %s", first)
	}
}

func TestNextFreeAddressSkipsUsedAddress(t *testing.T) {
	prefix := netip.MustParsePrefix("192.0.2.0/30")
	first, ok := nextFreeAddress(prefix, nil)
	if !ok || first.String() != "192.0.2.1" {
		t.Fatalf("first = %s %v", first, ok)
	}
	second, ok := nextFreeAddress(prefix, map[string]bool{first.String(): true})
	if !ok || second.String() != "192.0.2.2" {
		t.Fatalf("second = %s %v", second, ok)
	}
	if _, ok := nextFreeAddress(prefix, map[string]bool{"192.0.2.1": true, "192.0.2.2": true}); ok {
		t.Fatal("full prefix still returned an address")
	}
}

func TestCanonicalPoolPrefixRejectsHostAddress(t *testing.T) {
	prefix, err := canonicalPoolPrefix("198.51.100.0/24")
	if err != nil || prefix.String() != "198.51.100.0/24" {
		t.Fatalf("network = %s %v", prefix, err)
	}
	if _, err = canonicalPoolPrefix("198.51.100.5/24"); err == nil || err.Error() != "请填写网络地址，而不是网段中的主机地址" {
		t.Fatalf("host address error = %v", err)
	}
	if _, err = canonicalPoolPrefix("not-a-cidr"); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("invalid error = %v", err)
	}
	if _, err = canonicalPoolPrefix("0.0.0.0/8"); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("unspecified prefix = %v", err)
	}
	if _, err = canonicalPoolPrefix("127.0.0.0/8"); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("loopback prefix = %v", err)
	}
	if _, err = canonicalPoolPrefix("::/128"); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("unspecified ipv6 prefix = %v", err)
	}
	if _, err = canonicalPoolPrefix("::1/128"); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("loopback ipv6 prefix = %v", err)
	}
	if _, err = canonicalPoolPrefix("240.0.0.0/8"); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("reserved prefix = %v", err)
	}
	if _, err = canonicalPoolPrefix("255.255.255.0/24"); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("limited broadcast prefix = %v", err)
	}
	if _, err = canonicalPoolPrefix("ff00::/8"); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("multicast prefix = %v", err)
	}
	if _, err = canonicalPoolPrefix("fe80::/10"); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("link-local prefix = %v", err)
	}
	if _, err = canonicalPoolPrefix("169.254.0.0/16"); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("ipv4 link-local prefix = %v", err)
	}
	if _, err = canonicalPoolPrefix("169.254.0.0/31"); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("ipv4 link-local point-to-point prefix = %v", err)
	}
	if _, err = canonicalPoolPrefix("2001:db8::/32"); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("documentation prefix = %v", err)
	}
	if _, err = canonicalPoolPrefix("2001:db8::/127"); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("documentation point-to-point prefix = %v", err)
	}
	if _, err = canonicalPoolPrefix("fec0::/10"); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("site-local prefix = %v", err)
	}
	if _, err = canonicalPoolPrefix("fec0::/127"); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("site-local point-to-point prefix = %v", err)
	}
	if prefix, err = canonicalPoolPrefix("2001:db9::/64"); err != nil || prefix.String() != "2001:db9::/64" {
		t.Fatalf("usable ipv6 = %s %v", prefix, err)
	}
}

func TestPrefixesOverlapSameFamilyOnly(t *testing.T) {
	left := netip.MustParsePrefix("198.51.100.0/24")
	if !prefixesOverlap(left, netip.MustParsePrefix("198.51.100.0/25")) {
		t.Fatal("contained prefix was not overlapping")
	}
	if prefixesOverlap(left, netip.MustParsePrefix("203.0.113.0/24")) {
		t.Fatal("distinct prefixes overlapped")
	}
	if prefixesOverlap(left, netip.MustParsePrefix("2001:db9::/64")) {
		t.Fatal("different address families overlapped")
	}
}

func TestCreateIPPoolRejectsHostAndOverlap(t *testing.T) {
	db := newTestStore(t)
	host := createTestHost(t, db)
	ctx := context.Background()
	if err := db.CreateIPPool(ctx, IPPool{HostID: host.ID, Name: "lab", CIDR: "198.51.100.0/24"}); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateIPPool(ctx, IPPool{HostID: host.ID, Name: "hosty", CIDR: "198.51.100.5/24"}); err == nil || err.Error() != "请填写网络地址，而不是网段中的主机地址" {
		t.Fatalf("host address = %v", err)
	}
	if err := db.CreateIPPool(ctx, IPPool{HostID: host.ID, Name: "inside", CIDR: "198.51.100.0/25"}); err == nil || err.Error() != "地址池网段与 lab 重叠" {
		t.Fatalf("overlap = %v", err)
	}
	other := createTestHost(t, db)
	if err := db.CreateIPPool(ctx, IPPool{HostID: other.ID, Name: "same", CIDR: "198.51.100.0/24"}); err != nil {
		t.Fatalf("other host = %v", err)
	}
	if err := db.CreateIPPool(ctx, IPPool{HostID: host.ID, Name: "  lab  ", CIDR: "203.0.113.0/24"}); err == nil || err.Error() != "同名地址池已经存在" {
		t.Fatalf("duplicate name = %v", err)
	}
	if err := db.CreateIPPool(ctx, IPPool{HostID: host.ID, Name: "bad\nname", CIDR: "203.0.113.0/24"}); err == nil || err.Error() != "地址池名称无效" {
		t.Fatalf("control name = %v", err)
	}
	if err := db.CreateIPPool(ctx, IPPool{HostID: host.ID, Name: "unspecified", CIDR: "0.0.0.0/8"}); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("unspecified pool = %v", err)
	}
	if err := db.CreateIPPool(ctx, IPPool{HostID: host.ID, Name: "loopback", CIDR: "127.0.0.0/8"}); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("loopback pool = %v", err)
	}
	if err := db.CreateIPPool(ctx, IPPool{HostID: host.ID, Name: "reserved", CIDR: "240.0.0.0/8"}); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("reserved pool = %v", err)
	}
	if err := db.CreateIPPool(ctx, IPPool{HostID: host.ID, Name: "multicast", CIDR: "ff00::/8"}); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("multicast pool = %v", err)
	}
}

func TestAllocateIPSkipsNetworkAndBroadcast(t *testing.T) {
	db := newTestStore(t)
	host := createTestHost(t, db)
	ctx := context.Background()
	pool := IPPool{HostID: host.ID, Name: "usable", CIDR: "192.0.2.0/30"}
	if err := db.CreateIPPool(ctx, pool); err != nil {
		t.Fatal(err)
	}
	pools, err := db.ListIPPools(ctx, host.ID)
	if err != nil || len(pools) != 1 {
		t.Fatalf("pools = %+v %v", pools, err)
	}
	first, err := db.AllocateIP(ctx, pools[0].ID, "vm-a")
	if err != nil || first != "192.0.2.1" {
		t.Fatalf("first = %s %v", first, err)
	}
	second, err := db.AllocateIP(ctx, pools[0].ID, "vm-b")
	if err != nil || second != "192.0.2.2" {
		t.Fatalf("second = %s %v", second, err)
	}
	if _, err = db.AllocateIP(ctx, pools[0].ID, "vm-c"); err == nil || err.Error() != "地址池已满" {
		t.Fatalf("full pool = %v", err)
	}
}

func TestNextFreeAddressSkipsIPv6SubnetRouterAnycast(t *testing.T) {
	prefix := netip.MustParsePrefix("2001:db9::/127")
	first, ok := nextFreeAddress(prefix, nil)
	if !ok || first.String() != "2001:db9::1" {
		t.Fatalf("first = %s %v", first, ok)
	}
	if _, ok = nextFreeAddress(prefix, map[string]bool{first.String(): true}); ok {
		t.Fatal("only the anycast address remained")
	}
	point := netip.MustParsePrefix("2001:db9::/128")
	only, ok := nextFreeAddress(point, nil)
	if !ok || only.String() != "2001:db9::" {
		t.Fatalf("single address = %s %v", only, ok)
	}
}

func TestAllocateIPSkipsIPv6SubnetRouterAnycast(t *testing.T) {
	db := newTestStore(t)
	host := createTestHost(t, db)
	ctx := context.Background()
	if err := db.CreateIPPool(ctx, IPPool{HostID: host.ID, Name: "docs", CIDR: "2001:db8::/32"}); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("documentation pool = %v", err)
	}
	if err := db.CreateIPPool(ctx, IPPool{HostID: host.ID, Name: "site", CIDR: "fec0::/10"}); err == nil || err.Error() != "地址池网段无效" {
		t.Fatalf("site-local pool = %v", err)
	}
	if err := db.CreateIPPool(ctx, IPPool{HostID: host.ID, Name: "v6", CIDR: "2001:db9::/127"}); err != nil {
		t.Fatal(err)
	}
	pools, err := db.ListIPPools(ctx, host.ID)
	if err != nil || len(pools) != 1 {
		t.Fatalf("pools = %+v %v", pools, err)
	}
	address, err := db.AllocateIP(ctx, pools[0].ID, "vm-a")
	if err != nil || address != "2001:db9::1" {
		t.Fatalf("address = %s %v", address, err)
	}
	if _, err = db.AllocateIP(ctx, pools[0].ID, "vm-b"); err == nil || err.Error() != "地址池已满" {
		t.Fatalf("full pool = %v", err)
	}
}
