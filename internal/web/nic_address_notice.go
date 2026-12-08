package web

import (
	"encoding/xml"
	"strings"
)

// missingNICAddress is an interface that does not fill a MAC address. The
// NIC then has no recognizable address. The connection type and model are
// separate notices and are not consulted here. The notice only names the
// interface and never changes it.
type missingNICAddress struct {
	Label string
}

// nicsWithoutAddress lists interfaces that already exist but do not set a
// MAC address. A definition that cannot be parsed, and a guest with no
// interface, are not marked. The result never changes a NIC.
func nicsWithoutAddress(domainXML string) []missingNICAddress {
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
				Model struct {
					Type string `xml:"type,attr"`
				} `xml:"model"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingNICAddress
	for i, iface := range domain.Devices.Interfaces {
		if strings.TrimSpace(iface.MAC.Address) != "" {
			continue
		}
		label := strings.TrimSpace(iface.Type)
		if model := strings.TrimSpace(iface.Model.Type); model != "" {
			if label != "" {
				label += " · "
			}
			label += model
		}
		if label == "" {
			label = "网卡 " + itoa(uint32(i+1))
		}
		out = append(out, missingNICAddress{Label: label})
	}
	return out
}
