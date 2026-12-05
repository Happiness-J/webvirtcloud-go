package web

import (
	"encoding/xml"
	"strings"
)

// missingNICType is an interface whose connection type is not one of the
// known types. The NIC then has no explicit connection. The backend driver
// and bandwidth notices are separate and are not consulted here. The notice
// only names the interface and never changes it.
type missingNICType struct {
	MAC string
}

// nicsWithoutType lists interfaces that already exist but do not set a known
// connection type. A definition that cannot be parsed, and a guest with no
// interface, are not marked. The result never changes a NIC.
func nicsWithoutType(domainXML string) []missingNICType {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Interfaces []struct {
				Type string `xml:"type,attr"`
				MAC  struct {
					Address string `xml:"address,attr"`
				} `xml:"mac"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	known := map[string]bool{
		"bridge": true, "ethernet": true, "vhostuser": true, "network": true,
		"direct": true, "user": true, "internal": true, "mcast": true,
		"udp": true, "server": true, "client": true, "hostdev": true,
		"vdpa": true, "null": true, "vds": true,
	}
	var out []missingNICType
	for _, iface := range domain.Devices.Interfaces {
		if known[strings.ToLower(strings.TrimSpace(iface.Type))] {
			continue
		}
		out = append(out, missingNICType{MAC: strings.TrimSpace(iface.MAC.Address)})
	}
	return out
}
