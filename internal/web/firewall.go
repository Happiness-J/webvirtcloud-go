package web

import "fmt"

func firewallArgs(vm, mac string, antispoof bool) ([]string, error) {
	if !validMAC(mac) {
		return nil, fmt.Errorf("请选择要保护的网卡")
	}
	// virt-xml writes one nwfilter name. Direction, protocol and port are not
	// part of that name, so they cannot be saved from this form.
	filter := "allow-dhcp"
	if antispoof {
		filter = "clean-traffic"
	}
	return []string{vm, "--edit", "mac=" + mac, "--network", "filterref.filter=" + filter}, nil
}
