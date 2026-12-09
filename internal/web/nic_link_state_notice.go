package web

import (
	"encoding/xml"
	"strings"
)

// missingNICLinkState is an interface that already has a link element but
// whose state is not up or down. The NIC then has no link state. The existing
// down and virtio link-up notices are separate and do not fill this one. The
// notice only names the interface and never changes the link.
type missingNICLinkState struct {
	Label string
}

// nicsWithoutLinkState lists interfaces that already have a link element but
// whose state is empty or not up or down. An interface without a link element
// is not marked. A known model does not count as the state. A definition that
// cannot be parsed, and a guest with no interface, are not marked. The result
// never changes a NIC.
func nicsWithoutLinkState(domainXML string) []missingNICLinkState {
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
				Link struct {
					XMLName xml.Name
					State   string `xml:"state,attr"`
				} `xml:"link"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	known := map[string]bool{"up": true, "down": true}
	var out []missingNICLinkState
	for _, iface := range domain.Devices.Interfaces {
		if iface.Link.XMLName.Local == "" {
			continue
		}
		if known[strings.ToLower(strings.TrimSpace(iface.Link.State))] {
			continue
		}
		label := strings.TrimSpace(iface.MAC.Address)
		if label == "" {
			label = strings.TrimSpace(iface.Model.Type)
		}
		if label == "" {
			label = strings.TrimSpace(iface.Type)
		}
		out = append(out, missingNICLinkState{Label: label})
	}
	return out
}
