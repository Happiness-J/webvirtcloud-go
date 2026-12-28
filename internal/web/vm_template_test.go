package web

import (
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"webvirtcloud-go/internal/config"
	"webvirtcloud-go/internal/store"
)

func TestVMTemplateFieldsStayControlled(t *testing.T) {
	data, err := os.ReadFile("vm_template.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{"Hostname", "Username", "Address", "Gateway", "DNS"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %s", want)
		}
	}
	for _, blocked := range []string{"Password", "PrivateKey", "Token"} {
		if strings.Contains(text, blocked) {
			t.Fatalf("template handler contains %s", blocked)
		}
	}
}

func TestVMTemplateRejectsUnvalidatedCloudFields(t *testing.T) {
	secret := "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIFakeKeyMaterialForLogCheck"
	bad := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "bad host", Username: "operator",
	}
	if err := validateVMTemplate(bad); err == nil {
		t.Fatal("invalid hostname was stored as a template field")
	}
	if strings.Contains(errText(validateVMTemplate(bad)), secret) {
		t.Fatal("validation error echoed a key")
	}
	partial := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Address: "192.0.2.10/24",
	}
	if err := validateVMTemplate(partial); err == nil {
		t.Fatal("address without gateway was accepted")
	}
	injected := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Network: "default\n--file=/etc/passwd",
	}
	if err := validateVMTemplate(injected); err == nil {
		t.Fatal("network name with a newline was accepted")
	}
	offSubnet := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.10/24", Gateway: "198.51.100.1",
	}
	if err := validateVMTemplate(offSubnet); err == nil || err.Error() != "网关必须在客户机地址所在网段内" {
		t.Fatalf("off-subnet gateway = %v", err)
	}
	networkAddress := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.10/24", Gateway: "192.0.2.0",
	}
	if err := validateVMTemplate(networkAddress); err == nil {
		t.Fatal("network address accepted as gateway")
	}
	broadcast := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.10/24", Gateway: "192.0.2.255",
	}
	if err := validateVMTemplate(broadcast); err == nil || err.Error() != "网关必须在客户机地址所在网段内" {
		t.Fatalf("broadcast gateway = %v", err)
	}
	guestNetwork := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.0/24", Gateway: "192.0.2.1",
	}
	if err := validateVMTemplate(guestNetwork); err == nil || err.Error() != "客户机地址不能使用网络地址或广播地址" {
		t.Fatalf("guest network address = %v", err)
	}
	guestBroadcast := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.255/24", Gateway: "192.0.2.1",
	}
	if err := validateVMTemplate(guestBroadcast); err == nil || err.Error() != "客户机地址不能使用网络地址或广播地址" {
		t.Fatalf("guest broadcast address = %v", err)
	}
	guestIPv6Last := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db9::ffff:ffff:ffff:ffff/64", Gateway: "2001:db9::1",
	}
	if err := validateVMTemplate(guestIPv6Last); err == nil || err.Error() != "客户机地址不能使用网络地址或广播地址" {
		t.Fatalf("guest ipv6 last address = %v", err)
	}
	guestIPv6Short := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db9:ffff:ffff:ffff:ffff:ffff:ffff/32", Gateway: "2001:db9::1",
	}
	if err := validateVMTemplate(guestIPv6Short); err == nil || err.Error() != "客户机地址不能使用网络地址或广播地址" {
		t.Fatalf("guest ipv6 short prefix last address = %v", err)
	}
	pointToPoint := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.1/31", Gateway: "192.0.2.0",
	}
	if err := validateVMTemplate(pointToPoint); err != nil {
		t.Fatalf("ipv4 point-to-point host = %v", err)
	}
	pointToPointV6 := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db9::1/127", Gateway: "2001:db9::",
	}
	if err := validateVMTemplate(pointToPointV6); err != nil {
		t.Fatalf("ipv6 point-to-point host = %v", err)
	}
	mappedAddress := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "::ffff:192.0.2.10/128", Gateway: "2001:db9::1",
	}
	if err := validateVMTemplate(mappedAddress); err == nil || err.Error() != "客户机地址必须使用 CIDR，例如 192.0.2.10/24" {
		t.Fatalf("ipv4-mapped guest address = %v", err)
	}
	loopbackAddress := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "127.0.0.10/8", Gateway: "127.0.0.1",
	}
	if err := validateVMTemplate(loopbackAddress); err == nil || err.Error() != "客户机地址不能使用环回地址" {
		t.Fatalf("ipv4 loopback guest address = %v", err)
	}
	loopbackV6 := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "::1/128", Gateway: "::",
	}
	if err := validateVMTemplate(loopbackV6); err == nil || err.Error() != "客户机地址不能使用环回地址" {
		t.Fatalf("ipv6 loopback guest address = %v", err)
	}
	unspecifiedAddress := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "0.0.0.0/8", Gateway: "0.0.0.1",
	}
	if err := validateVMTemplate(unspecifiedAddress); err == nil || err.Error() != "客户机地址不能使用未指定地址或链路本地地址" {
		t.Fatalf("unspecified guest address = %v", err)
	}
	unspecifiedV6 := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "::/128", Gateway: "::1",
	}
	if err := validateVMTemplate(unspecifiedV6); err == nil || err.Error() != "客户机地址不能使用未指定地址或链路本地地址" {
		t.Fatalf("ipv6 unspecified guest address = %v", err)
	}
	linkLocalAddress := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "169.254.1.10/16", Gateway: "169.254.1.1",
	}
	if err := validateVMTemplate(linkLocalAddress); err == nil || err.Error() != "客户机地址不能使用未指定地址或链路本地地址" {
		t.Fatalf("link-local guest address = %v", err)
	}
	linkLocalV6 := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "fe80::10/64", Gateway: "fe80::1",
	}
	if err := validateVMTemplate(linkLocalV6); err == nil || err.Error() != "客户机地址不能使用未指定地址或链路本地地址" {
		t.Fatalf("ipv6 link-local guest address = %v", err)
	}
	multicastAddress := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "239.1.1.10/8", Gateway: "239.1.1.1",
	}
	if err := validateVMTemplate(multicastAddress); err == nil || err.Error() != "客户机地址不能使用组播地址" {
		t.Fatalf("multicast guest address = %v", err)
	}
	multicastV6 := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "ff00::10/8", Gateway: "ff00::1",
	}
	if err := validateVMTemplate(multicastV6); err == nil || err.Error() != "客户机地址不能使用组播地址" {
		t.Fatalf("ipv6 multicast guest address = %v", err)
	}
	reservedAddress := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "240.0.0.10/8", Gateway: "240.0.0.1",
	}
	if err := validateVMTemplate(reservedAddress); err == nil || err.Error() != "客户机地址不能使用保留地址" {
		t.Fatalf("reserved guest address = %v", err)
	}
	reservedHighAddress := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "255.1.1.10/8", Gateway: "255.1.1.1",
	}
	if err := validateVMTemplate(reservedHighAddress); err == nil || err.Error() != "客户机地址不能使用保留地址" {
		t.Fatalf("reserved high guest address = %v", err)
	}
	documentationAddress := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db8::10/64", Gateway: "2001:db8::1",
	}
	if err := validateVMTemplate(documentationAddress); err == nil || err.Error() != "客户机地址不能使用文档地址" {
		t.Fatalf("documentation guest address = %v", err)
	}
	documentationPoint := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db8::1/127", Gateway: "2001:db8::",
	}
	if err := validateVMTemplate(documentationPoint); err == nil || err.Error() != "客户机地址不能使用文档地址" {
		t.Fatalf("documentation point-to-point guest address = %v", err)
	}
	unusableGateway := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "1.2.3.4/1", Gateway: "127.0.0.1",
	}
	if err := validateVMTemplate(unusableGateway); err == nil || err.Error() != "网关不能使用环回地址、未指定地址或链路本地地址" {
		t.Fatalf("loopback gateway = %v", err)
	}
	unspecifiedGateway := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "::10/96", Gateway: "::",
	}
	if err := validateVMTemplate(unspecifiedGateway); err == nil || err.Error() != "网关不能使用环回地址、未指定地址或链路本地地址" {
		t.Fatalf("unspecified gateway = %v", err)
	}
	linkLocalGateway := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "169.1.1.10/8", Gateway: "169.254.1.1",
	}
	if err := validateVMTemplate(linkLocalGateway); err == nil || err.Error() != "网关不能使用环回地址、未指定地址或链路本地地址" {
		t.Fatalf("link-local gateway = %v", err)
	}
	linkLocalMulticastGateway := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.10/1", Gateway: "224.0.0.1",
	}
	if err := validateVMTemplate(linkLocalMulticastGateway); err == nil || err.Error() != "网关不能使用环回地址、未指定地址或链路本地地址" {
		t.Fatalf("link-local multicast gateway = %v", err)
	}
	multicastGateway := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.10/1", Gateway: "239.1.1.1",
	}
	if err := validateVMTemplate(multicastGateway); err == nil || err.Error() != "网关不能使用组播地址" {
		t.Fatalf("multicast gateway = %v", err)
	}
	multicastGatewayV6 := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db9::10/0", Gateway: "ff00::1",
	}
	if err := validateVMTemplate(multicastGatewayV6); err == nil || err.Error() != "网关不能使用组播地址" {
		t.Fatalf("ipv6 multicast gateway = %v", err)
	}
	loopbackGatewayV6 := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "::10/16", Gateway: "::1",
	}
	if err := validateVMTemplate(loopbackGatewayV6); err == nil || err.Error() != "网关不能使用环回地址、未指定地址或链路本地地址" {
		t.Fatalf("ipv6 loopback gateway = %v", err)
	}
	if err := validateVMTemplate(store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "1.2.3.4/1", Gateway: "1.2.3.1",
	}); err != nil {
		t.Fatalf("wide usable gateway = %v", err)
	}
	reservedGateway := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "240.1.1.10/16", Gateway: "240.1.1.1",
	}
	if err := validateVMTemplate(reservedGateway); err == nil || err.Error() != "客户机地址不能使用保留地址" {
		t.Fatalf("reserved gateway = %v", err)
	}
	reservedWideGateway := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.0.10/2", Gateway: "240.0.0.1",
	}
	if err := validateVMTemplate(reservedWideGateway); err == nil || err.Error() != "网关不能使用保留地址" {
		t.Fatalf("wide reserved gateway = %v", err)
	}
	documentationWideGateway := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001::10/16", Gateway: "2001:db8::1",
	}
	if err := validateVMTemplate(documentationWideGateway); err == nil || err.Error() != "网关不能使用文档地址" {
		t.Fatalf("wide documentation gateway = %v", err)
	}
	good := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 40, Network: "default", OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.10/24", Gateway: "192.0.2.1", DNS: "192.0.2.53",
	}
	if err := validateVMTemplate(good); err != nil {
		t.Fatal(err)
	}
	ipv6Last := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db9::10/64", Gateway: "2001:db9::ffff:ffff:ffff:ffff",
	}
	if err := validateVMTemplate(ipv6Last); err == nil || err.Error() != "网关必须在客户机地址所在网段内" {
		t.Fatalf("ipv6 last address gateway = %v", err)
	}
	ipv6Host := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db9::10/64", Gateway: "2001:db9::1",
	}
	if err := validateVMTemplate(ipv6Host); err != nil {
		t.Fatal(err)
	}
	sameAddress := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.10/24", Gateway: "192.0.2.10",
	}
	if err := validateVMTemplate(sameAddress); err == nil || err.Error() != "网关必须在客户机地址所在网段内" {
		t.Fatalf("gateway equals guest = %v", err)
	}
	sameAddressV6 := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db9::10/64", Gateway: "2001:db9::10",
	}
	if err := validateVMTemplate(sameAddressV6); err == nil || err.Error() != "网关必须在客户机地址所在网段内" {
		t.Fatalf("ipv6 gateway equals guest = %v", err)
	}
	unusableDNS := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.10/24", Gateway: "192.0.2.1", DNS: "0.0.0.0",
	}
	if err := validateVMTemplate(unusableDNS); err == nil || err.Error() != "DNS 地址无效" {
		t.Fatalf("unspecified dns = %v", err)
	}
	mismatchedDNS := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db9::10/64", Gateway: "2001:db9::1", DNS: "192.0.2.53",
	}
	if err := validateVMTemplate(mismatchedDNS); err == nil || err.Error() != "DNS 地址必须与客户机地址使用同一地址族" {
		t.Fatalf("mismatched dns = %v", err)
	}
	sameFamilyDNS := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db9::10/64", Gateway: "2001:db9::1", DNS: "2001:db9::53",
	}
	if err := validateVMTemplate(sameFamilyDNS); err != nil {
		t.Fatalf("ipv6 dns = %v", err)
	}
	loopbackDNS := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.10/24", Gateway: "192.0.2.1", DNS: "127.0.0.1",
	}
	if err := validateVMTemplate(loopbackDNS); err == nil || err.Error() != "DNS 地址无效" {
		t.Fatalf("loopback dns = %v", err)
	}
	loopbackDNSV6 := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db9::10/64", Gateway: "2001:db9::1", DNS: "::1",
	}
	if err := validateVMTemplate(loopbackDNSV6); err == nil || err.Error() != "DNS 地址无效" {
		t.Fatalf("ipv6 loopback dns = %v", err)
	}
	linkLocalDNS := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.10/24", Gateway: "192.0.2.1", DNS: "169.254.1.1",
	}
	if err := validateVMTemplate(linkLocalDNS); err == nil || err.Error() != "DNS 地址无效" {
		t.Fatalf("link-local dns = %v", err)
	}
	linkLocalDNSV6 := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db9::10/64", Gateway: "2001:db9::1", DNS: "fe80::1",
	}
	if err := validateVMTemplate(linkLocalDNSV6); err == nil || err.Error() != "DNS 地址无效" {
		t.Fatalf("ipv6 link-local dns = %v", err)
	}
	zonedDNS := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db9::10/64", Gateway: "2001:db9::1", DNS: "2001:db9::53%eth0",
	}
	if err := validateVMTemplate(zonedDNS); err == nil || err.Error() != "DNS 地址无效" {
		t.Fatalf("zoned dns = %v", err)
	}
	mappedDNS := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db9::10/64", Gateway: "2001:db9::1", DNS: "::ffff:192.0.2.53",
	}
	if err := validateVMTemplate(mappedDNS); err == nil || err.Error() != "DNS 地址无效" {
		t.Fatalf("ipv4-mapped dns = %v", err)
	}
	selfDNS := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.10/24", Gateway: "192.0.2.1", DNS: "192.0.2.10",
	}
	if err := validateVMTemplate(selfDNS); err == nil || err.Error() != "DNS 地址不能是客户机地址" {
		t.Fatalf("dns equals guest = %v", err)
	}
	selfDNSV6 := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db9::10/64", Gateway: "2001:db9::1", DNS: "2001:db9::10",
	}
	if err := validateVMTemplate(selfDNSV6); err == nil || err.Error() != "DNS 地址不能是客户机地址" {
		t.Fatalf("ipv6 dns equals guest = %v", err)
	}
	networkDNS := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.10/24", Gateway: "192.0.2.1", DNS: "192.0.2.0",
	}
	if err := validateVMTemplate(networkDNS); err == nil || err.Error() != "DNS 地址无效" {
		t.Fatalf("network dns = %v", err)
	}
	broadcastDNS := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.10/24", Gateway: "192.0.2.1", DNS: "192.0.2.255",
	}
	if err := validateVMTemplate(broadcastDNS); err == nil || err.Error() != "DNS 地址无效" {
		t.Fatalf("broadcast dns = %v", err)
	}
	prefixEndDNS := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db9::10/64", Gateway: "2001:db9::1", DNS: "2001:db9::ffff:ffff:ffff:ffff",
	}
	if err := validateVMTemplate(prefixEndDNS); err == nil || err.Error() != "DNS 地址无效" {
		t.Fatalf("ipv6 prefix-end dns = %v", err)
	}
	pointDNS := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.1/31", Gateway: "192.0.2.0", DNS: "192.0.2.0",
	}
	if err := validateVMTemplate(pointDNS); err != nil {
		t.Fatalf("point-to-point dns = %v", err)
	}
	limitedBroadcastDNS := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.10/24", Gateway: "192.0.2.1", DNS: "255.255.255.255",
	}
	if err := validateVMTemplate(limitedBroadcastDNS); err == nil || err.Error() != "DNS 地址无效" {
		t.Fatalf("limited broadcast dns = %v", err)
	}
	reservedDNS := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.10/24", Gateway: "192.0.2.1", DNS: "240.0.0.1",
	}
	if err := validateVMTemplate(reservedDNS); err == nil || err.Error() != "DNS 地址无效" {
		t.Fatalf("reserved dns = %v", err)
	}
	reservedHighDNS := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "192.0.2.10/24", Gateway: "192.0.2.1", DNS: "255.1.1.1",
	}
	if err := validateVMTemplate(reservedHighDNS); err == nil || err.Error() != "DNS 地址无效" {
		t.Fatalf("reserved high dns = %v", err)
	}
	documentationDNS := store.VMTemplate{
		Name: "web-small", VCPUs: 2, MemoryGB: 4, DiskGB: 20, OSVariant: "generic",
		Hostname: "web-01", Username: "operator", Address: "2001:db9::10/64", Gateway: "2001:db9::1", DNS: "2001:db8::53",
	}
	if err := validateVMTemplate(documentationDNS); err == nil || err.Error() != "DNS 地址无效" {
		t.Fatalf("documentation dns = %v", err)
	}
}

func TestCloudInitSeedOmitsKeyFromLogsAndKeepsPrivateMode(t *testing.T) {
	dir := t.TempDir()
	key := "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIFakeKeyMaterialForLogCheck operator"
	spec := cloudInitSpec{Hostname: "web-01", Username: "operator", SSHKey: key, Address: "192.0.2.10/24", Gateway: "192.0.2.1", DNS: "192.0.2.53"}
	path, err := writeCloudInitSeed(dir, spec)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("seed mode = %o", info.Mode().Perm())
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(body)
	if !strings.Contains(text, key) || !strings.Contains(text, "192.0.2.10/24") {
		t.Fatal("seed dropped the public key or address")
	}
	for _, badKey := range []string{
		"ssh-ed25519 " + strings.Repeat("!", 16),
		"ssh-ed25519 " + strings.Repeat("A", 16) + " comment with spaces",
	} {
		if err := (cloudInitSpec{Hostname: "web-01", Username: "operator", SSHKey: badKey}).validate(); err == nil {
			t.Fatalf("accepted invalid SSH public key %q", badKey)
		}
	}

	if strings.Contains(text, "password") || strings.Contains(path, key) {
		t.Fatal("seed path or body kept a password or the raw key outside the file")
	}
	var logs strings.Builder
	server := &Server{log: slog.New(slog.NewTextHandler(&logs, nil)), cfg: config.Config{ImageDir: dir}}
	server.logRequestError(httptest.NewRequest(http.MethodPost, "/hosts/host/vms/new", nil), "validate queued command", errors.New("命令参数无效"))
	if strings.Contains(logs.String(), "FakeKeyMaterial") || strings.Contains(logs.String(), key) {
		t.Fatal("request log contained the SSH public key")
	}
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func TestCloneKeepsDisksIndependentAndRejectsSameName(t *testing.T) {
	_, err := cloneArgs("web", "web", false)
	if err == nil || !strings.Contains(err.Error(), "不能与源虚拟机相同") {
		t.Fatalf("same name err = %v", err)
	}
	args, err := cloneArgs("web", "web-2", false)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(args, " ")
	for _, blocked := range []string{"--file", "--reflink", "size=", "/var/lib/libvirt/images/web"} {
		if strings.Contains(joined, blocked) {
			t.Fatalf("clone reused a source disk path or linked flag: %s", joined)
		}
	}
	if args[0] != "--original" || args[2] != "--name" || args[4] != "--auto-clone" {
		t.Fatalf("clone args = %#v", args)
	}
}
