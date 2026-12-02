package web

import (
	"encoding/xml"
	"strings"
)

// blankHostMTUNIC is a NIC whose virtio driver does not name a host-side
// MTU. QEMU maps a missing or blank host_mtu to the default host frame size.
// The guest MTU element is a different setting and does not fill this one.
// The notice only names the interface and never changes the NIC.
type blankHostMTUNIC struct {
	MAC string
}

// nicsWithoutHostMTU lists interfaces that already exist but do not fill in
// driver host_mtu. A definition that cannot be parsed, and a guest with no
// interface, are not marked. Any model is listed, because the backlog asks
// for every existing NIC rather than virtio only. The result never changes a
// NIC.
func nicsWithoutHostMTU(domainXML string) []blankHostMTUNIC {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Interfaces []struct {
				MAC struct {
					Address string `xml:"address,attr"`
				} `xml:"mac"`
				Driver struct {
					HostMTU string `xml:"host_mtu,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []blankHostMTUNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.TrimSpace(iface.Driver.HostMTU) != "" {
			continue
		}
		out = append(out, blankHostMTUNIC{
			MAC: strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
		})
	}
	return out
}
