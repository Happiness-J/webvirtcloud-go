package web

import (
	"encoding/xml"
	"strings"
)

// linkDownNIC is a network interface whose link is explicitly down. A missing
// link state is not the same as down. The existing link-up notice is separate
// and does not fill this one. The notice only names the interface and never
// changes the link.
type linkDownNIC struct {
	MAC   string
	Model string
}

// nicsWithLinkDown lists interfaces whose link state is down. A missing or
// blank state, and a state written as up, are not marked. The model is not
// used as a filter. A definition that cannot be parsed, and a guest with no
// interface, are not marked. The result never changes the link.
func nicsWithLinkDown(domainXML string) []linkDownNIC {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Interfaces []struct {
				MAC struct {
					Address string `xml:"address,attr"`
				} `xml:"mac"`
				Model struct {
					Type string `xml:"type,attr"`
				} `xml:"model"`
				Link struct {
					State string `xml:"state,attr"`
				} `xml:"link"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []linkDownNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Link.State)) != "down" {
			continue
		}
		out = append(out, linkDownNIC{
			MAC:   strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
			Model: strings.TrimSpace(iface.Model.Type),
		})
	}
	return out
}
