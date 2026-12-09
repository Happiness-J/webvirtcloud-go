package web

import (
	"encoding/xml"
	"strings"
)

// missingNICBackend is an interface that does not name a backend type. The
// NIC then has no backend. The driver name notice is separate and does not
// fill this one. The notice only names the interface and never changes it.
type missingNICBackend struct {
	Label string
}

// nicsWithoutBackend lists interfaces that already exist but do not fill
// backend type. A known driver name, model, or connection type does not count
// as the backend. A definition that cannot be parsed, and a guest with no
// interface, are not marked. The result never changes a NIC.
func nicsWithoutBackend(domainXML string) []missingNICBackend {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Interfaces []struct {
				Type    string `xml:"type,attr"`
				Backend struct {
					Type string `xml:"type,attr"`
				} `xml:"backend"`
				MAC struct {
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
	var out []missingNICBackend
	for _, iface := range domain.Devices.Interfaces {
		if strings.TrimSpace(iface.Backend.Type) != "" {
			continue
		}
		label := strings.TrimSpace(iface.MAC.Address)
		if label == "" {
			label = strings.TrimSpace(iface.Model.Type)
		}
		if label == "" {
			label = strings.TrimSpace(iface.Type)
		}
		out = append(out, missingNICBackend{Label: label})
	}
	return out
}
