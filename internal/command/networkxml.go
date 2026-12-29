package command

import (
	"encoding/xml"
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
)

var bridgeNamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,14}$`)

// NetworkDefinition is the narrow set of libvirt networks the panel creates.
type NetworkDefinition struct {
	Name    string
	Mode    string
	Bridge  string
	Address string
	Prefix  int
	DHCP    DHCPRange
}

// DHCPRange is an inclusive IPv4 address range inside a virtual network.
type DHCPRange struct {
	Start string
	End   string
}

// NetworkXML returns a persistent libvirt network definition for NAT, an
// existing host bridge, or an isolated network with no forwarding.
func NetworkXML(def NetworkDefinition) (string, error) {
	if err := validateActionOperand(def.Name); err != nil || strings.Contains(def.Name, "-") {
		return "", fmt.Errorf("虚拟网络名称无效")
	}
	prefix := ""
	if def.Mode != "bridge" {
		ip, err := netip.ParseAddr(def.Address)
		// 255.255.255.0 parses as an ordinary network address, but its gateway
		// is the limited broadcast address. 169.254.0.0 is link-local: its
		// gateway would also be link-local. 224.0.0.0 is multicast: its gateway
		// would also be multicast. 240.0.0.0/4 is reserved for future use, so
		// its gateway would be reserved too. libvirt would define a network no
		// guest can use.
		if err != nil || !ip.Is4() || ip.IsUnspecified() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsMulticast() || multicastIPv4Network(ip) || reservedIPv4Network(ip) {
			return "", fmt.Errorf("网络地址无效")
		}
		if def.Prefix < 8 || def.Prefix > 29 {
			return "", fmt.Errorf("网络前缀无效")
		}
		network := netip.PrefixFrom(ip, def.Prefix).Masked()
		if network.Addr() != ip {
			return "", fmt.Errorf("请填写网络地址，而不是网段中的主机地址")
		}
		start, end, err := selectedDHCPRange(network, def.DHCP)
		if err != nil {
			return "", err
		}
		gateway := network.Addr().Next()
		prefix = fmt.Sprintf("<ip address='%s' prefix='%d'><dhcp><range start='%s' end='%s'/></dhcp></ip>", gateway, def.Prefix, start, end)
	}
	var body string
	switch def.Mode {
	case "nat":
		body = "<forward mode='nat'/>" + prefix
	case "isolated":
		body = prefix
	case "bridge":
		if !bridgeNamePattern.MatchString(def.Bridge) {
			return "", fmt.Errorf("桥接名称无效")
		}
		body = fmt.Sprintf("<forward mode='bridge'/><bridge name='%s'/>", def.Bridge)
	default:
		return "", fmt.Errorf("网络模式无效")
	}
	return fmt.Sprintf("<network><name>%s</name>%s</network>", def.Name, body), nil
}

func multicastIPv4Network(ip netip.Addr) bool {
	if !ip.Is4() {
		return false
	}
	// 224.0.0.0/4 is multicast. The gateway is the next address, so
	// 224.0.0.0 would define 224.0.0.1, which is multicast too.
	return ip.Compare(netip.MustParseAddr("224.0.0.0")) >= 0 && ip.Compare(netip.MustParseAddr("240.0.0.0")) < 0
}

func reservedIPv4Network(ip netip.Addr) bool {
	if !ip.Is4() {
		return false
	}
	// 240.0.0.0/4 through the limited broadcast is not a usable virtual
	// network. 255.255.255.0 is inside that range; its next address is
	// 255.255.255.255.
	return ip.Compare(netip.MustParseAddr("240.0.0.0")) >= 0
}

func selectedDHCPRange(network netip.Prefix, custom DHCPRange) (string, string, error) {
	if custom.Start == "" && custom.End == "" {
		start, end := dhcpRange(network)
		return start, end, nil
	}
	start, err := netip.ParseAddr(custom.Start)
	end, endErr := netip.ParseAddr(custom.End)
	if err != nil || endErr != nil || !start.Is4() || !end.Is4() || !start.Less(end) {
		return "", "", fmt.Errorf("DHCP 范围无效")
	}
	if !network.Contains(start) || !network.Contains(end) {
		return "", "", fmt.Errorf("DHCP 范围必须落在网络地址内")
	}
	gateway := network.Addr().Next()
	last := lastAddress(network)
	if start == gateway || end == gateway || start == last || end == last || start == network.Addr() || end == network.Addr() {
		return "", "", fmt.Errorf("DHCP 范围不能占用网络地址、网关或广播地址")
	}
	return start.String(), end.String(), nil
}

func lastAddress(network netip.Prefix) netip.Addr {
	network = network.Masked()
	raw := network.Addr().As4()
	hostBits := network.Addr().BitLen() - network.Bits()
	for bit := 0; bit < hostBits; bit++ {
		raw[3-bit/8] |= 1 << (bit % 8)
	}
	return netip.AddrFrom4(raw)
}

func dhcpRange(network netip.Prefix) (string, string) {
	gateway := network.Addr().Next()
	last := lastAddress(network)
	end := last.Prev()
	start := gateway
	// Prefer the tenth address, matching the usual .10 start, but never
	// walk onto the broadcast address. A /29 only has five usable hosts
	// after the gateway, so the range starts at the next host instead.
	for i := 1; i < 10 && start.Next().Less(last); i++ {
		start = start.Next()
	}
	if !start.Less(end) {
		start = gateway.Next()
	}
	return start.String(), end.String()
}

var networkXMLPattern = regexp.MustCompile(`^<network><name>[A-Za-z0-9][A-Za-z0-9._-]{0,127}</name>(<forward mode='nat'/>|<forward mode='bridge'/><bridge name='[A-Za-z][A-Za-z0-9_-]{0,14}'/>|)(<ip address='(?:\d{1,3}\.){3}\d{1,3}' prefix='(?:[8-9]|[12][0-9])'><dhcp><range start='(?:\d{1,3}\.){3}\d{1,3}' end='(?:\d{1,3}\.){3}\d{1,3}'/></dhcp></ip>|)</network>$`)

// ValidateNetworkXML accepts only definitions produced by NetworkXML.
func ValidateNetworkXML(value string) error {
	if !networkXMLPattern.MatchString(value) || strings.Contains(value, "..") {
		return fmt.Errorf("虚拟网络定义无效")
	}
	if !strings.Contains(value, "<ip ") {
		return nil
	}
	address := between(value, "address='", "'")
	prefixText := between(value, "prefix='", "'")
	start := between(value, "start='", "'")
	end := between(value, "end='", "'")
	prefix, err := strconv.Atoi(prefixText)
	ip, ipErr := netip.ParseAddr(address)
	if err != nil || ipErr != nil || prefix < 8 || prefix > 29 || !ip.Is4() {
		return fmt.Errorf("虚拟网络定义无效")
	}
	network := netip.PrefixFrom(ip, prefix).Masked()
	if network.Addr().Next() != ip {
		return fmt.Errorf("虚拟网络定义无效")
	}
	if _, _, err = selectedDHCPRange(network, DHCPRange{Start: start, End: end}); err != nil {
		return fmt.Errorf("虚拟网络定义无效")
	}
	return nil
}

// DHCPRangeXML returns one DHCP range element for net-update.
func DHCPRangeXML(network netip.Prefix, custom DHCPRange) (string, error) {
	start, end, err := selectedDHCPRange(network, custom)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("<range start='%s' end='%s'/>", start, end), nil
}

// DHCPHostXML returns one static DHCP host element for net-update.
func DHCPHostXML(network netip.Prefix, mac, address string) (string, error) {
	if !macPattern.MatchString(mac) {
		return "", fmt.Errorf("MAC 地址无效")
	}
	ip, err := netip.ParseAddr(address)
	if err != nil || !ip.Is4() {
		return "", fmt.Errorf("静态地址无效")
	}
	if !network.Contains(ip) {
		return "", fmt.Errorf("静态地址不在该网络内")
	}
	gateway := network.Addr().Next()
	if ip == network.Addr() || ip == gateway || ip == lastAddress(network) {
		return "", fmt.Errorf("静态地址不能使用网络地址、网关或广播地址")
	}
	return fmt.Sprintf("<host mac='%s' ip='%s'/>", strings.ToLower(mac), ip), nil
}

var macPattern = regexp.MustCompile(`(?i)^[0-9a-f]{2}(?::[0-9a-f]{2}){5}$`)

func between(value, start, end string) string {
	i := strings.Index(value, start)
	if i < 0 {
		return ""
	}
	value = value[i+len(start):]
	j := strings.Index(value, end)
	if j < 0 {
		return ""
	}
	return value[:j]
}

type definedNetwork struct {
	IPs []struct {
		Address string `xml:"address,attr"`
		Prefix  int    `xml:"prefix,attr"`
		Netmask string `xml:"netmask,attr"`
	} `xml:"ip"`
}

// NetworkIPv4Prefix returns the first IPv4 prefix in a libvirt network
// definition. A bridge with no IP, or an unreadable address, reports false so
// the caller can skip it. The gateway address is masked back to the network.
func NetworkIPv4Prefix(xmlText string) (netip.Prefix, bool) {
	var doc definedNetwork
	if err := xml.Unmarshal([]byte(xmlText), &doc); err != nil {
		return netip.Prefix{}, false
	}
	for _, ip := range doc.IPs {
		addr, err := netip.ParseAddr(strings.TrimSpace(ip.Address))
		if err != nil || !addr.Is4() {
			continue
		}
		bits := ip.Prefix
		if bits == 0 && strings.TrimSpace(ip.Netmask) != "" {
			parsed, ok := ipv4MaskBits(ip.Netmask)
			if !ok {
				continue
			}
			bits = parsed
		}
		if bits < 0 || bits > 32 {
			continue
		}
		return netip.PrefixFrom(addr, bits).Masked(), true
	}
	return netip.Prefix{}, false
}

func ipv4MaskBits(mask string) (int, bool) {
	addr, err := netip.ParseAddr(strings.TrimSpace(mask))
	if err != nil || !addr.Is4() {
		return 0, false
	}
	raw := addr.As4()
	bits := 0
	seenZero := false
	for _, b := range raw {
		for shift := 7; shift >= 0; shift-- {
			if b&(1<<shift) != 0 {
				if seenZero {
					return 0, false
				}
				bits++
				continue
			}
			seenZero = true
		}
	}
	return bits, true
}
