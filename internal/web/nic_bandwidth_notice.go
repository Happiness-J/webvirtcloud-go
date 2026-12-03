package web

import (
	"encoding/xml"
	"strings"
)

// missingBandwidthNIC is an interface that does not set both inbound and
// outbound bandwidth averages. Traffic in the missing direction then has no
// bandwidth ceiling. Guest and host MTU notices are separate and are not
// consulted here. The notice only names the interface and never changes it.
type missingBandwidthNIC struct {
	MAC string
}

// nicsWithoutBandwidthAverage lists interfaces that already exist but do
// not set both bandwidth inbound average and outbound average. A definition
// that cannot be parsed, and a guest with no interface, are not marked.
// The result never changes a NIC.
func nicsWithoutBandwidthAverage(domainXML string) []missingBandwidthNIC {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Interfaces []struct {
				MAC struct {
					Address string `xml:"address,attr"`
				} `xml:"mac"`
				Bandwidth struct {
					Inbound struct {
						Average string `xml:"average,attr"`
					} `xml:"inbound"`
					Outbound struct {
						Average string `xml:"average,attr"`
					} `xml:"outbound"`
				} `xml:"bandwidth"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingBandwidthNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.TrimSpace(iface.Bandwidth.Inbound.Average) != "" && strings.TrimSpace(iface.Bandwidth.Outbound.Average) != "" {
			continue
		}
		out = append(out, missingBandwidthNIC{MAC: strings.TrimSpace(iface.MAC.Address)})
	}
	return out
}
