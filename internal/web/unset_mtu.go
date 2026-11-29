package web

import (
	"encoding/xml"
	"strings"
)

// unsetMTUNIC is a NIC whose MTU was left empty. The notice only names the
// interface and never changes the MTU.
type unsetMTUNIC struct {
	MAC string
}

func unsetMTUNICs(domainXML string) []unsetMTUNIC {
	var domain struct {
		Devices struct {
			Interfaces []struct {
				MAC struct {
					Address string `xml:"address,attr"`
				} `xml:"mac"`
				MTU struct {
					Size string `xml:"size,attr"`
				} `xml:"mtu"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []unsetMTUNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.TrimSpace(iface.MTU.Size) != "" {
			continue
		}
		out = append(out, unsetMTUNIC{MAC: strings.ToLower(strings.TrimSpace(iface.MAC.Address))})
	}
	return out
}
