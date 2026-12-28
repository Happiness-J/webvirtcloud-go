package store

import (
	"context"
	"fmt"
	"net/netip"
	"strings"
	"unicode"
	"unicode/utf8"

	"webvirtcloud-go/internal/id"
)

type IPPool struct {
	ID       string
	HostID   string
	Name     string
	CIDR     string
	Floating bool
}

type IPAllocation struct {
	ID      string
	PoolID  string
	Address string
	Owner   string
}

func (db *Store) CreateIPPool(ctx context.Context, pool IPPool) error {
	prefix, err := canonicalPoolPrefix(pool.CIDR)
	if err != nil {
		return err
	}
	pool.CIDR = prefix.String()
	pool.Name = strings.TrimSpace(pool.Name)
	if err := validPoolName(pool.Name); err != nil {
		return err
	}
	existing, err := db.ListIPPools(ctx, pool.HostID)
	if err != nil {
		return err
	}
	for _, item := range existing {
		other, parseErr := netip.ParsePrefix(item.CIDR)
		if parseErr != nil {
			continue
		}
		if prefixesOverlap(prefix, other) {
			return fmt.Errorf("地址池网段与 %s 重叠", item.Name)
		}
		if item.Name == pool.Name {
			return fmt.Errorf("同名地址池已经存在")
		}
	}
	if pool.ID == "" {
		pool.ID = id.New("pool")
	}
	_, err = db.pool.Exec(ctx, `INSERT INTO ip_pools(id,host_id,name,cidr,floating) VALUES($1,$2,$3,$4,$5)`, pool.ID, pool.HostID, pool.Name, pool.CIDR, pool.Floating)
	if IsUniqueViolation(err) {
		return fmt.Errorf("同名地址池已经存在")
	}
	return err
}

func validPoolName(name string) error {
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 64 {
		return fmt.Errorf("地址池名称无效")
	}
	for _, r := range name {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return fmt.Errorf("地址池名称无效")
		}
	}
	return nil
}

func canonicalPoolPrefix(raw string) (netip.Prefix, error) {
	prefix, err := netip.ParsePrefix(strings.TrimSpace(raw))
	if err != nil || !prefix.IsValid() {
		return netip.Prefix{}, fmt.Errorf("地址池网段无效")
	}
	masked := prefix.Masked()
	if masked != prefix {
		return netip.Prefix{}, fmt.Errorf("请填写网络地址，而不是网段中的主机地址")
	}
	// 0.0.0.0/8 is unspecified and 127.0.0.0/8 is loopback. The guest stack
	// already owns both, so a pool there would allocate addresses no NIC can
	// use. 169.254.0.0/16 is IPv4 link-local, and 240.0.0.0/4 is reserved for
	// future use, including the limited broadcast. ff00::/8 is multicast,
	// fe80::/10 is link-local, and fec0::/10 is deprecated site-local. None of
	// those prefixes can be assigned to a guest from this pool.
	if unspecifiedOrLoopbackPrefix(masked) || linkLocalIPv4Prefix(masked) || reservedIPv4Prefix(masked) || unusableIPv6Prefix(masked) {
		return netip.Prefix{}, fmt.Errorf("地址池网段无效")
	}
	return masked, nil
}

func unspecifiedOrLoopbackPrefix(prefix netip.Prefix) bool {
	ip := prefix.Addr()
	if ip.Is4In6() {
		return false
	}
	// A prefix that starts in 0.0.0.0/8 or 127.0.0.0/8, or in ::/128 or
	// ::1/128, only contains addresses the guest stack will not assign.
	if ip.Is4() {
		return ip.Compare(netip.MustParseAddr("1.0.0.0")) < 0 ||
			(ip.Compare(netip.MustParseAddr("127.0.0.0")) >= 0 && ip.Compare(netip.MustParseAddr("128.0.0.0")) < 0)
	}
	return ip == netip.MustParseAddr("::") || ip == netip.MustParseAddr("::1")
}

func linkLocalIPv4Prefix(prefix netip.Prefix) bool {
	ip := prefix.Addr()
	if !ip.Is4() {
		return false
	}
	// 169.254.0.0/16 is link-local unicast (RFC 3927). A guest already uses
	// that range for address autoconfiguration, so a pool there cannot hand
	// out an address the NIC will keep.
	return ip.Compare(netip.MustParseAddr("169.254.0.0")) >= 0 && ip.Compare(netip.MustParseAddr("169.255.0.0")) < 0
}

func reservedIPv4Prefix(prefix netip.Prefix) bool {
	ip := prefix.Addr()
	if !ip.Is4() {
		return false
	}
	return ip.Compare(netip.MustParseAddr("240.0.0.0")) >= 0
}

func unusableIPv6Prefix(prefix netip.Prefix) bool {
	ip := prefix.Addr()
	if !ip.Is6() || ip.Is4In6() {
		return false
	}
	// ff00::/8 is multicast. fe80::/10 is link-local unicast. fec0::/10 is
	// the deprecated site-local prefix (RFC 3879). 2001:db8::/32 is
	// documentation (RFC 3849). All four parse as ordinary prefixes, but a
	// guest cannot use an address allocated from them.
	if ip.Compare(netip.MustParseAddr("ff00::")) >= 0 {
		return true
	}
	if ip.Compare(netip.MustParseAddr("fe80::")) >= 0 && ip.Compare(netip.MustParseAddr("fec0::")) < 0 {
		return true
	}
	if ip.Compare(netip.MustParseAddr("fec0::")) >= 0 && ip.Compare(netip.MustParseAddr("ff00::")) < 0 {
		return true
	}
	return ip.Compare(netip.MustParseAddr("2001:db8::")) >= 0 && ip.Compare(netip.MustParseAddr("2001:db9::")) < 0
}

func prefixesOverlap(left, right netip.Prefix) bool {
	if !left.IsValid() || !right.IsValid() || left.Addr().BitLen() != right.Addr().BitLen() {
		return false
	}
	return left.Overlaps(right)
}

func (db *Store) IPPoolOnHost(ctx context.Context, hostID, poolID string) (bool, error) {
	var ok bool
	err := db.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM ip_pools WHERE host_id=$1 AND id=$2)`, hostID, poolID).Scan(&ok)
	return ok, err
}

func (db *Store) ListIPPools(ctx context.Context, hostID string) ([]IPPool, error) {
	rows, err := db.pool.Query(ctx, `SELECT id,host_id,name,cidr,floating FROM ip_pools WHERE host_id=$1 ORDER BY name`, hostID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []IPPool
	for rows.Next() {
		var item IPPool
		if err := rows.Scan(&item.ID, &item.HostID, &item.Name, &item.CIDR, &item.Floating); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (db *Store) IPPoolName(ctx context.Context, hostID, poolID string) (string, error) {
	var name string
	err := db.pool.QueryRow(ctx, `SELECT name FROM ip_pools WHERE host_id=$1 AND id=$2`, hostID, poolID).Scan(&name)
	return name, err
}

func (db *Store) DeleteIPPool(ctx context.Context, hostID, poolID string) error {
	tag, err := db.pool.Exec(ctx, `DELETE FROM ip_pools WHERE host_id=$1 AND id=$2`, hostID, poolID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("地址池不存在")
	}
	return nil
}

func (db *Store) AllocateIP(ctx context.Context, poolID, owner string) (string, error) {
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var cidr string
	if err := tx.QueryRow(ctx, `SELECT cidr FROM ip_pools WHERE id=$1 FOR UPDATE`, poolID).Scan(&cidr); err != nil {
		return "", err
	}
	prefix, err := netip.ParsePrefix(cidr)
	if err != nil {
		return "", err
	}
	rows, err := tx.Query(ctx, `SELECT address FROM ip_allocations WHERE pool_id=$1`, poolID)
	if err != nil {
		return "", err
	}
	used := map[string]bool{}
	for rows.Next() {
		var address string
		if err := rows.Scan(&address); err != nil {
			rows.Close()
			return "", err
		}
		used[address] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", err
	}
	address, ok := nextFreeAddress(prefix, used)
	if !ok {
		return "", fmt.Errorf("地址池已满")
	}
	if _, err = tx.Exec(ctx, `INSERT INTO ip_allocations(id,pool_id,address,owner) VALUES($1,$2,$3,$4)`, id.New("ip"), poolID, address.String(), owner); err != nil {
		return "", err
	}
	return address.String(), tx.Commit(ctx)
}

func nextFreeAddress(prefix netip.Prefix, used map[string]bool) (netip.Addr, bool) {
	if !prefix.IsValid() {
		return netip.Addr{}, false
	}
	address := prefix.Addr()
	last := prefixLast(prefix)
	// Ordinary IPv4 networks reserve the first and last addresses.
	// /31 and /32 networks use every address. A single IPv6 address does
	// too. Every wider IPv6 prefix reserves its first address as the
	// subnet-router anycast (RFC 4291). A /127 has only one host bit, so
	// the IPv4-style "two host bits" test would hand that anycast out.
	if reserveFirstAddress(prefix) {
		address = address.Next()
	}
	for prefix.Contains(address) {
		reservedLast := address == last && reserveLastAddress(prefix)
		if !reservedLast && !used[address.String()] {
			return address, true
		}
		next := address.Next()
		if next == address || !prefix.Contains(next) {
			break
		}
		address = next
	}
	return netip.Addr{}, false
}

func reserveFirstAddress(prefix netip.Prefix) bool {
	hostBits := prefix.Addr().BitLen() - prefix.Bits()
	if prefix.Addr().Is4() {
		return hostBits >= 2
	}
	// /128 is one assignable address. Anything wider reserves the first
	// address as the subnet-router anycast.
	return hostBits >= 1
}

func reserveLastAddress(prefix netip.Prefix) bool {
	// IPv6 has no broadcast address. Only an IPv4 prefix with a network
	// and a broadcast address reserves its last address.
	return prefix.Addr().Is4() && prefix.Addr().BitLen()-prefix.Bits() >= 2
}
func prefixLast(prefix netip.Prefix) netip.Addr {
	raw := prefix.Addr().AsSlice()
	hostBits := len(raw)*8 - prefix.Bits()
	for i := len(raw) - 1; i >= 0 && hostBits > 0; i-- {
		bits := hostBits
		if bits > 8 {
			bits = 8
		}
		raw[i] |= 0xff >> (8 - bits)
		hostBits -= bits
	}
	addr, ok := netip.AddrFromSlice(raw)
	if !ok {
		return prefix.Addr()
	}
	return addr
}

func (db *Store) ReleaseIP(ctx context.Context, poolID, address string) error {
	_, err := db.pool.Exec(ctx, `DELETE FROM ip_allocations WHERE pool_id=$1 AND address=$2`, poolID, address)
	return err
}

func (db *Store) ListIPAllocations(ctx context.Context, poolID string) ([]IPAllocation, error) {
	rows, err := db.pool.Query(ctx, `SELECT id,pool_id,address,owner FROM ip_allocations WHERE pool_id=$1 ORDER BY address`, poolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []IPAllocation
	for rows.Next() {
		var item IPAllocation
		if err := rows.Scan(&item.ID, &item.PoolID, &item.Address, &item.Owner); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
