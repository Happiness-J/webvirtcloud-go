package web

import (
	"encoding/xml"
	"strings"
)

// missingNICFilter is an interface that does not name a traffic filter. The
// NIC then has no filter. The model and address notices are separate and do
// not fill this one. The notice only names the interface and never changes
// it.
type missingNICFilter struct {
	Label string
}

// nicsWithoutFilter lists interfaces that already exist but do not fill
// filterref filter. A known model or address does not count as the filter.
// A definition that cannot be parsed, and a guest with no interface, are
// not marked. The result never changes a NIC.
func nicsWithoutFilter(domainXML string) []missingNICFilter {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Interfaces []struct {
				Type      string `xml:"type,attr"`
				FilterRef struct {
					Filter string `xml:"filter,attr"`
				} `xml:"filterref"`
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
	var out []missingNICFilter
	for _, iface := range domain.Devices.Interfaces {
		if strings.TrimSpace(iface.FilterRef.Filter) != "" {
			continue
		}
		label := strings.TrimSpace(iface.MAC.Address)
		if label == "" {
			label = strings.TrimSpace(iface.Model.Type)
		}
		if label == "" {
			label = strings.TrimSpace(iface.Type)
		}
		out = append(out, missingNICFilter{Label: label})
	}
	return out
}
