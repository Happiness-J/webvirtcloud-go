package libvirt

import (
	"encoding/xml"
	"fmt"
	"strings"
)

type networkDomain struct {
	Devices struct {
		Interfaces []networkInterface `xml:"interface"`
	} `xml:"devices"`
}

type networkInterface struct {
	Type   string `xml:"type,attr"`
	Source struct {
		Network string `xml:"network,attr"`
	} `xml:"source"`
}

// DomainUsesNetwork reports whether a domain XML attaches an interface to the
// named libvirt virtual network. Host bridges are not virtual networks, so a
// matching bridge name does not count.
func DomainUsesNetwork(domainXML, networkName string) bool {
	networkName = strings.TrimSpace(networkName)
	if networkName == "" || strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	for {
		var domain networkDomain
		if err := decoder.Decode(&domain); err != nil {
			return false
		}
		for _, iface := range domain.Devices.Interfaces {
			if iface.Type == "network" && iface.Source.Network == networkName {
				return true
			}
		}
	}
}

// NetworkInUseError names the virtual machines that still reference a network.
type NetworkInUseError struct {
	Network string
	VMs     []string
}

func (e *NetworkInUseError) Error() string {
	return fmt.Sprintf("虚拟网络 %s 仍被 %s 使用", e.Network, strings.Join(e.VMs, "、"))
}
