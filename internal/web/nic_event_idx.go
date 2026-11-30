package web

import (
	"encoding/xml"
	"strings"
)

// openEventIdxNIC is a virtio NIC whose driver still uses event index.
// Libvirt treats a missing event_idx, and any value other than off, as the
// event index still on. The notice never changes the driver.
type openEventIdxNIC struct {
	MAC      string
	EventIdx string
}

func virtioNICsWithoutEventIdxOff(domainXML string) []openEventIdxNIC {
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
				Driver struct {
					EventIdx string `xml:"event_idx,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []openEventIdxNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(iface.Driver.EventIdx))
		if value == "off" {
			continue
		}
		out = append(out, openEventIdxNIC{
			MAC:      strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
			EventIdx: value,
		})
	}
	return out
}
