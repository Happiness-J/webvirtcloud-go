package command

import (
	"net/netip"
	"strings"
	"testing"
)

func TestNetworkXML(t *testing.T) {
	xmlText, err := NetworkXML(NetworkDefinition{Name: "lab", Mode: "nat", Address: "192.0.2.0", Prefix: 24})
	if err != nil || ValidateNetworkXML(xmlText) != nil {
		t.Fatalf("nat xml=%q err=%v", xmlText, err)
	}
	if xmlText != "<network><name>lab</name><forward mode='nat'/><ip address='192.0.2.1' prefix='24'><dhcp><range start='192.0.2.10' end='192.0.2.254'/></dhcp></ip></network>" {
		t.Fatalf("nat xml=%s", xmlText)
	}
	xmlText, err = NetworkXML(NetworkDefinition{Name: "lab", Mode: "bridge", Bridge: "br0"})
	if err != nil || ValidateNetworkXML(xmlText) != nil || xmlText != "<network><name>lab</name><forward mode='bridge'/><bridge name='br0'/></network>" {
		t.Fatalf("bridge xml=%q err=%v", xmlText, err)
	}
	if _, err = NetworkXML(NetworkDefinition{Name: "lab", Mode: "nat", Address: "192.0.2.5", Prefix: 24}); err == nil {
		t.Fatal("host address accepted as network address")
	}
	if _, err = NetworkXML(NetworkDefinition{Name: "lab", Mode: "nat", Address: "255.255.255.0", Prefix: 24}); err == nil || err.Error() != "网络地址无效" {
		t.Fatalf("limited broadcast network accepted: %v", err)
	}
	if _, err = NetworkXML(NetworkDefinition{Name: "lab", Mode: "nat", Address: "169.254.0.0", Prefix: 16}); err == nil || err.Error() != "网络地址无效" {
		t.Fatalf("link-local network accepted: %v", err)
	}
	if _, err = NetworkXML(NetworkDefinition{Name: "lab", Mode: "nat", Address: "224.0.0.0", Prefix: 4}); err == nil || err.Error() != "网络地址无效" {
		t.Fatalf("multicast network accepted: %v", err)
	}
	if _, err = NetworkXML(NetworkDefinition{Name: "lab", Mode: "nat", Address: "239.0.0.0", Prefix: 8}); err == nil || err.Error() != "网络地址无效" {
		t.Fatalf("multicast 239/8 network accepted: %v", err)
	}
	if _, err = NetworkXML(NetworkDefinition{Name: "lab", Mode: "nat", Address: "240.0.0.0", Prefix: 8}); err == nil || err.Error() != "网络地址无效" {
		t.Fatalf("reserved network accepted: %v", err)
	}
	if _, err = NetworkXML(NetworkDefinition{Name: "lab", Mode: "nat", Address: "255.0.0.0", Prefix: 8}); err == nil || err.Error() != "网络地址无效" {
		t.Fatalf("reserved 255/8 network accepted: %v", err)
	}
	if _, err = NetworkXML(NetworkDefinition{Name: "lab", Mode: "bridge", Bridge: "../br0"}); err == nil {
		t.Fatal("invalid bridge accepted")
	}
	if _, err = NetworkXML(NetworkDefinition{Name: "lab-net", Mode: "nat", Address: "192.0.2.0", Prefix: 24}); err == nil {
		t.Fatal("hyphenated network name accepted")
	}
	if err = ValidateNetworkXML("<network><name>lab</name><forward mode='nat'/></network>"); err != nil {
		t.Fatal(err)
	}
}

func TestNetworkXMLCustomDHCPAndStaticHost(t *testing.T) {
	xmlText, err := NetworkXML(NetworkDefinition{Name: "lab", Mode: "isolated", Address: "192.0.2.0", Prefix: 24, DHCP: DHCPRange{Start: "192.0.2.20", End: "192.0.2.80"}})
	if err != nil || ValidateNetworkXML(xmlText) != nil || !strings.Contains(xmlText, "address='192.0.2.1'") || !strings.Contains(xmlText, "start='192.0.2.20'") {
		t.Fatalf("custom xml=%q err=%v", xmlText, err)
	}
	if _, err = NetworkXML(NetworkDefinition{Name: "lab", Mode: "nat", Address: "192.0.2.0", Prefix: 24, DHCP: DHCPRange{Start: "192.0.2.1", End: "192.0.2.20"}}); err == nil {
		t.Fatal("gateway accepted inside dhcp range")
	}
	network := netip.MustParsePrefix("192.0.2.0/24")
	host, err := DHCPHostXML(network, "52:54:00:AA:BB:CC", "192.0.2.40")
	if err != nil || host != "<host mac='52:54:00:aa:bb:cc' ip='192.0.2.40'/>" {
		t.Fatalf("host=%q err=%v", host, err)
	}
	if _, err = DHCPHostXML(network, "not-a-mac", "192.0.2.40"); err == nil {
		t.Fatal("invalid mac accepted")
	}
	if _, err = DHCPHostXML(network, "52:54:00:aa:bb:cc", "198.51.100.40"); err == nil || err.Error() != "静态地址不在该网络内" {
		t.Fatal("address outside network accepted or message unclear")
	}
	if _, err = DHCPHostXML(network, "52:54:00:aa:bb:cc", "192.0.2.0"); err == nil || err.Error() != "静态地址不能使用网络地址、网关或广播地址" {
		t.Fatal("network address accepted or message unclear")
	}
	if _, err = DHCPHostXML(network, "52:54:00:aa:bb:cc", "192.0.2.255"); err == nil || err.Error() != "静态地址不能使用网络地址、网关或广播地址" {
		t.Fatal("broadcast address accepted or message unclear")
	}
	if _, err = DHCPHostXML(network, "52:54:00:aa:bb:cc", "192.0.2.1"); err == nil || err.Error() != "静态地址不能使用网络地址、网关或广播地址" {
		t.Fatal("gateway accepted as a static lease")
	}
}

func TestNetworkXMLWidePrefixKeepsBroadcast(t *testing.T) {
	network := netip.MustParsePrefix("10.0.0.0/8")
	if got := lastAddress(network); got != netip.MustParseAddr("10.255.255.255") {
		t.Fatalf("last = %s", got)
	}
	if _, err := DHCPHostXML(network, "52:54:00:aa:bb:cc", "10.255.255.255"); err == nil || err.Error() != "静态地址不能使用网络地址、网关或广播地址" {
		t.Fatalf("wide broadcast err = %v", err)
	}
	if _, err := NetworkXML(NetworkDefinition{Name: "lab", Mode: "nat", Address: "10.0.0.0", Prefix: 8, DHCP: DHCPRange{Start: "10.0.0.10", End: "10.255.255.255"}}); err == nil {
		t.Fatal("wide prefix accepted the broadcast address")
	}
	xmlText, err := NetworkXML(NetworkDefinition{Name: "lab", Mode: "nat", Address: "10.0.0.0", Prefix: 8})
	if err != nil || ValidateNetworkXML(xmlText) != nil || !strings.Contains(xmlText, "end='10.255.255.254'") {
		t.Fatalf("wide xml=%q err=%v", xmlText, err)
	}
}

func TestNetworkXMLSmallPrefixAvoidsGateway(t *testing.T) {
	xmlText, err := NetworkXML(NetworkDefinition{Name: "lab", Mode: "nat", Address: "192.0.2.0", Prefix: 29})
	if err != nil || ValidateNetworkXML(xmlText) != nil {
		t.Fatalf("xml=%q err=%v", xmlText, err)
	}
	if !strings.Contains(xmlText, "address='192.0.2.1'") || !strings.Contains(xmlText, "start='192.0.2.2'") || !strings.Contains(xmlText, "end='192.0.2.6'") {
		t.Fatalf("xml=%s", xmlText)
	}
	xmlText, err = NetworkXML(NetworkDefinition{Name: "lab", Mode: "isolated", Address: "192.0.2.0", Prefix: 28})
	if err != nil || ValidateNetworkXML(xmlText) != nil || !strings.Contains(xmlText, "start='192.0.2.10'") || !strings.Contains(xmlText, "end='192.0.2.14'") {
		t.Fatalf("wider xml=%q err=%v", xmlText, err)
	}
}

func TestNetworkIPv4Prefix(t *testing.T) {
	prefix, ok := NetworkIPv4Prefix("<network><name>default</name><ip address='192.168.122.1' netmask='255.255.255.0'/></network>")
	if !ok || prefix.String() != "192.168.122.0/24" {
		t.Fatalf("netmask prefix = %s ok=%v", prefix, ok)
	}
	prefix, ok = NetworkIPv4Prefix("<network><name>lab</name><ip address='10.251.37.1' prefix='24'/></network>")
	if !ok || prefix.String() != "10.251.37.0/24" {
		t.Fatalf("prefix attribute = %s ok=%v", prefix, ok)
	}
	if _, ok = NetworkIPv4Prefix("<network><name>br</name><forward mode='bridge'/><bridge name='br0'/></network>"); ok {
		t.Fatal("bridge without an address should not report a prefix")
	}
}
