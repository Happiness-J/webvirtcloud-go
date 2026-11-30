package web

import (
	"encoding/xml"
	"strings"
)

// blankLinkNIC is a virtio NIC whose link state is not written as up.
// Libvirt treats a missing link element as unspecified rather than an
// explicit up. The notice never changes the link.
type blankLinkNIC struct {
	MAC   string
	State string
}

func virtioNICsWithoutLinkUp(domainXML string) []blankLinkNIC {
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
	var out []blankLinkNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		state := strings.ToLower(strings.TrimSpace(iface.Link.State))
		if state == "up" {
			continue
		}
		out = append(out, blankLinkNIC{
			MAC:   strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
			State: state,
		})
	}
	return out
}
