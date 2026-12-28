package web

import (
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"

	"webvirtcloud-go/internal/id"
)

type cloudInitSpec struct {
	Hostname string
	Username string
	SSHKey   string
	Address  string
	Gateway  string
	DNS      string
}

func (s cloudInitSpec) enabled() bool {
	return s.Hostname != "" || s.Username != "" || s.SSHKey != "" || s.Address != "" || s.Gateway != "" || s.DNS != ""
}

func (s cloudInitSpec) validate() error {
	if !s.enabled() {
		return nil
	}
	if err := validateCloudHostname(s.Hostname); err != nil {
		return err
	}
	if err := validateCloudUser(s.Username); err != nil {
		return err
	}
	if s.SSHKey != "" && !validSSHPublicKey(s.SSHKey) {
		return fmt.Errorf("SSH 公钥格式无效")
	}
	if s.Address != "" {
		if _, _, err := net.ParseCIDR(s.Address); err != nil {
			return fmt.Errorf("客户机地址必须使用 CIDR，例如 192.0.2.10/24")
		}
	}
	if s.Gateway != "" && net.ParseIP(s.Gateway) == nil {
		return fmt.Errorf("网关地址无效")
	}
	if (s.Address == "") != (s.Gateway == "") {
		return fmt.Errorf("静态网络需要同时填写地址和网关")
	}
	if s.Address != "" && s.Gateway != "" {
		if err := guestHostAddress(s.Address); err != nil {
			return err
		}
		if err := gatewayOnAddress(s.Address, s.Gateway); err != nil {
			return err
		}
	}
	servers := strings.Fields(s.DNS)
	for _, server := range servers {
		if err := usableDNSAddress(server); err != nil {
			return err
		}
	}
	if err := dnsMatchesAddress(s.Address, servers); err != nil {
		return err
	}
	return nil
}

// gatewayOnAddress requires the static route to be a different usable host
// on the guest subnet. A gateway outside that prefix, or the guest address
// itself, is still a valid IP, but cloud-init would install a default route
// the interface cannot reach. Loopback, unspecified, and link-local next
// hops are rejected for the same reason. A non-link-local multicast next
// hop is rejected too: link-local multicast is only part of that range.
// guestHostAddress requires the static address to be a host on its prefix.
// The network address and the broadcast address are valid CIDRs, but they
// cannot be assigned to the interface cloud-init configures. A /31 or /127
// has no broadcast: both addresses are usable point-to-point hosts. An
// IPv4-mapped address parses as IPv6, but netplan would configure an address
// the guest stack treats as IPv4.
func guestHostAddress(address string) error {
	prefix, err := netip.ParsePrefix(address)
	if err != nil || prefix.Addr().Is4In6() {
		return fmt.Errorf("客户机地址必须使用 CIDR，例如 192.0.2.10/24")
	}
	// Loopback is a valid host address, but cloud-init would assign it to
	// the guest NIC. The guest stack already owns 127.0.0.0/8 and ::1.
	// Unspecified, link-local, and other multicast addresses are also valid
	// CIDRs, but they are not an address the guest can use as its static
	// interface address. Link-local multicast is only part of that range.
	// 240.0.0.0/4 is reserved for future use: the guest stack will not use
	// it as a static interface address. 2001:db8::/32 is documentation
	// (RFC 3849) and is not an address the guest can use either.
	ip := prefix.Addr()
	if ip.IsLoopback() {
		return fmt.Errorf("客户机地址不能使用环回地址")
	}
	if ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return fmt.Errorf("客户机地址不能使用未指定地址或链路本地地址")
	}
	if ip.IsMulticast() {
		return fmt.Errorf("客户机地址不能使用组播地址")
	}
	if documentationIPv6Address(ip) {
		return fmt.Errorf("客户机地址不能使用文档地址")
	}
	if reservedIPv4Address(ip) {
		return fmt.Errorf("客户机地址不能使用保留地址")
	}
	if reservedPrefixAddress(prefix.Masked(), prefix.Addr()) {
		return fmt.Errorf("客户机地址不能使用网络地址或广播地址")
	}
	return nil
}

// usableDNSAddress rejects an address cloud-init would write as a resolver
// that no guest can query. Unspecified, multicast, limited broadcast,
// link-local, loopback, documentation, IPv4-mapped, and zone-scoped addresses
// parse as IPs,
// and an IPv4 resolver on an IPv6-only address is a different family from the
// interface netplan configures. An IPv4-mapped address looks like IPv6 but names an
// IPv4 resolver the guest stack may not query. Loopback names a resolver on
// the guest itself, which is not running when the interface comes up.
func usableDNSAddress(server string) error {
	ip, err := netip.ParseAddr(server)
	// A zone such as fe80::1%eth0 is valid for a link-local socket, but the
	// guest has no such interface name. netplan would store a resolver the
	// guest cannot query.
	if err != nil || !ip.IsValid() || ip.Zone() != "" || ip.Is4In6() || ip.IsUnspecified() || ip.IsMulticast() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsLoopback() {
		return fmt.Errorf("DNS 地址无效")
	}
	// 255.255.255.255 is the limited broadcast, not a resolver. It is outside
	// every ordinary guest prefix, so the on-subnet broadcast check never
	// sees it. netplan would still write it as a nameserver. 240.0.0.0/4 is
	// reserved for future use and is not a resolver either.
	if ip.Is4() && (ip == netip.MustParseAddr("255.255.255.255") || reservedIPv4Address(ip)) {
		return fmt.Errorf("DNS 地址无效")
	}
	// 2001:db8::/32 is documentation (RFC 3849). It parses as a global
	// address, but a guest cannot query a resolver there.
	if documentationIPv6Address(ip) {
		return fmt.Errorf("DNS 地址无效")
	}
	return nil
}

func dnsMatchesAddress(address string, servers []string) error {
	if address == "" || len(servers) == 0 {
		return nil
	}
	prefix, err := netip.ParsePrefix(address)
	if err != nil {
		return fmt.Errorf("客户机地址必须使用 CIDR，例如 192.0.2.10/24")
	}
	network := prefix.Masked()
	for _, server := range servers {
		ip, err := netip.ParseAddr(server)
		if err != nil {
			return fmt.Errorf("DNS 地址无效")
		}
		if prefix.Addr().BitLen() != ip.BitLen() {
			return fmt.Errorf("DNS 地址必须与客户机地址使用同一地址族")
		}
		if ip == prefix.Addr() {
			return fmt.Errorf("DNS 地址不能是客户机地址")
		}
		// The network and broadcast addresses are not resolvers. A /31 or
		// /127 has no broadcast, so both hosts stay valid.
		if network.Contains(ip) && reservedPrefixAddress(network, ip) {
			return fmt.Errorf("DNS 地址无效")
		}
	}
	return nil
}

func gatewayOnAddress(address, gateway string) error {
	prefix, err := netip.ParsePrefix(address)
	if err != nil {
		return fmt.Errorf("客户机地址必须使用 CIDR，例如 192.0.2.10/24")
	}
	ip, err := netip.ParseAddr(gateway)
	if err != nil {
		return fmt.Errorf("网关地址无效")
	}
	network := prefix.Masked()
	if prefix.Addr().BitLen() != ip.BitLen() || !network.Contains(ip) || ip == prefix.Addr() {
		return fmt.Errorf("网关必须在客户机地址所在网段内")
	}
	// A loopback, unspecified, or link-local next hop can sit inside a
	// prefix the guest accepted, but cloud-init would install a default
	// route the interface cannot use. Check this before the network and
	// broadcast rule: those addresses overlap unspecified and link-local
	// ranges, and the next hop is still unusable.
	if ip.IsLoopback() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return fmt.Errorf("网关不能使用环回地址、未指定地址或链路本地地址")
	}
	// Link-local multicast is already rejected above. The rest of the
	// multicast range, such as 239.1.1.1, is still a valid address inside a
	// wide prefix and would be installed as the default route.
	if ip.IsMulticast() {
		return fmt.Errorf("网关不能使用组播地址")
	}
	// 2001:db8::/32 is documentation (RFC 3849). A prefix inside that range,
	// or a wide prefix that contains one of those addresses, would install
	// it as the default route. The guest stack cannot use that next hop.
	if documentationIPv6Address(ip) {
		return fmt.Errorf("网关不能使用文档地址")
	}
	// 240.0.0.0/4 is reserved. A prefix inside that range, or a wide prefix
	// that contains one of those addresses, would install it as the default
	// route. The guest stack cannot use that next hop.
	if reservedIPv4Address(ip) {
		return fmt.Errorf("网关不能使用保留地址")
	}
	if reservedPrefixAddress(network, ip) {
		return fmt.Errorf("网关必须在客户机地址所在网段内")
	}
	return nil
}

func documentationIPv6Address(ip netip.Addr) bool {
	if !ip.Is6() || ip.Is4In6() {
		return false
	}
	// 2001:db8::/32 is the documentation prefix (RFC 3849).
	return ip.Compare(netip.MustParseAddr("2001:db8::")) >= 0 && ip.Compare(netip.MustParseAddr("2001:db9::")) < 0
}

func reservedIPv4Address(ip netip.Addr) bool {
	if !ip.Is4() {
		return false
	}
	// 240.0.0.0/4 through the limited broadcast is not a usable host,
	// gateway, or resolver.
	return ip.Compare(netip.MustParseAddr("240.0.0.0")) >= 0
}

func prefixHasBroadcast(network netip.Prefix) bool {
	bits := network.Bits()
	return bits >= 0 && network.Addr().BitLen()-bits >= 2
}

func reservedPrefixAddress(network netip.Prefix, ip netip.Addr) bool {
	if prefixHasBroadcast(network) && (ip == network.Addr() || ip == broadcastAddress(network)) {
		return true
	}
	return false
}

func broadcastAddress(network netip.Prefix) netip.Addr {
	raw := network.Addr().AsSlice()
	hostBits := network.Addr().BitLen() - network.Bits()
	for bit := 0; bit < hostBits && bit < len(raw)*8; bit++ {
		raw[len(raw)-1-bit/8] |= 1 << (bit % 8)
	}
	parsed, ok := netip.AddrFromSlice(raw)
	if !ok {
		return network.Addr()
	}
	return parsed
}

func validateCloudHostname(value string) error {
	if value == "" || len(value) > 253 {
		return fmt.Errorf("主机名长度无效")
	}
	for _, label := range strings.Split(value, ".") {
		if label == "" || len(label) > 63 || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return fmt.Errorf("主机名无效")
		}
		for _, r := range label {
			if !(r == '-' || r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z') {
				return fmt.Errorf("主机名只能包含字母、数字、点和连字符")
			}
		}
	}
	return nil
}

func validateCloudUser(value string) error {
	if value == "" || len(value) > 32 || strings.HasPrefix(value, "-") {
		return fmt.Errorf("用户名无效")
	}
	for _, r := range value {
		if !(r == '-' || r == '_' || r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z') {
			return fmt.Errorf("用户名只能包含字母、数字、下划线和连字符")
		}
	}
	return nil
}

func validSSHPublicKey(value string) bool {
	if strings.ContainsAny(value, "\r\n\x00") || len(value) > 4096 {
		return false
	}
	fields := strings.Fields(value)
	if len(fields) < 2 || len(fields) > 3 {
		return false
	}
	switch fields[0] {
	case "ssh-ed25519", "ssh-rsa", "ecdsa-sha2-nistp256", "ecdsa-sha2-nistp384", "ecdsa-sha2-nistp521", "sk-ssh-ed25519@openssh.com":
	default:
		return false
	}
	if len(fields[1]) < 16 || strings.Trim(fields[1], "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789+/=") != "" {
		return false
	}
	return len(fields) < 3 || !strings.ContainsAny(fields[2], "\r\n\x00")
}

func writeCloudInitSeed(root string, spec cloudInitSpec) (string, error) {
	if err := spec.validate(); err != nil {
		return "", err
	}
	if !spec.enabled() {
		return "", nil
	}
	dir := filepath.Join(root, "cloud-init")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", fmt.Errorf("无法创建 cloud-init 目录")
	}
	path := filepath.Join(dir, id.New("cidata")+".iso")
	content := renderCloudInitSeed(spec)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return "", fmt.Errorf("无法写入 cloud-init 配置")
	}
	return path, nil
}

func renderCloudInitSeed(spec cloudInitSpec) string {
	var user strings.Builder
	user.WriteString("#cloud-config\nhostname: ")
	user.WriteString(yamlScalar(spec.Hostname))
	user.WriteString("\nmanage_etc_hosts: true\nusers:\n  - name: ")
	user.WriteString(yamlScalar(spec.Username))
	user.WriteString("\n    sudo: ALL=(ALL) NOPASSWD:ALL\n    groups: sudo\n    shell: /bin/bash\n    lock_passwd: true\n")
	if spec.SSHKey != "" {
		user.WriteString("    ssh_authorized_keys:\n      - ")
		user.WriteString(yamlScalar(spec.SSHKey))
		user.WriteByte('\n')
	}
	user.WriteString("ssh_pwauth: false\n")
	network := "version: 2\n"
	if spec.Address != "" {
		network += "ethernets:\n  id0:\n    match:\n      driver: virtio\n    dhcp4: false\n    addresses:\n      - " + yamlScalar(spec.Address) + "\n    routes:\n      - to: default\n        via: " + yamlScalar(spec.Gateway) + "\n"
		if spec.DNS != "" {
			network += "    nameservers:\n      addresses: [" + yamlList(strings.Fields(spec.DNS)) + "]\n"
		}
	}
	return user.String() + "\n--- network-config ---\n" + network
}

func yamlScalar(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func yamlList(values []string) string {
	quoted := make([]string, len(values))
	for i, value := range values {
		quoted[i] = yamlScalar(value)
	}
	return strings.Join(quoted, ", ")
}
