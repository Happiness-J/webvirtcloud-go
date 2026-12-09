package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingNICMTU is an interface that already has an mtu element whose size
// is blank or not a positive integer. The NIC then has no usable MTU. An
// interface without an mtu element is not marked. The model notice is
// separate and is not consulted here. The notice only names the interface
// and never changes it.
type missingNICMTU struct {
	MAC string
}

// nicsWithoutMTUSize lists interfaces that already exist and set an mtu
// element, but whose size is empty or not a positive whole number. An
// interface that omits mtu is not marked. A definition that cannot be
// parsed, and a guest with no interface, are not marked. The result never
// changes a NIC.
func nicsWithoutMTUSize(domainXML string) []missingNICMTU {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Interfaces []struct {
				MAC struct {
					Address string `xml:"address,attr"`
				} `xml:"mac"`
				MTU *struct {
					Size string `xml:"size,attr"`
				} `xml:"mtu"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingNICMTU
	for _, iface := range domain.Devices.Interfaces {
		if iface.MTU == nil {
			continue
		}
		value, err := strconv.ParseUint(strings.TrimSpace(iface.MTU.Size), 10, 64)
		if err == nil && value > 0 {
			continue
		}
		out = append(out, missingNICMTU{MAC: strings.TrimSpace(iface.MAC.Address)})
	}
	return out
}
