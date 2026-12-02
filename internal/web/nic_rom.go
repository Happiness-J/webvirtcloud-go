package web

import (
	"encoding/xml"
	"strings"
)

// enabledBootROMNIC is a NIC whose boot ROM is still allowed to load. Libvirt
// treats a missing rom element, a missing enabled attribute, and any value
// other than no as the option ROM still available. Model, link state, and
// transmit mode are different settings and do not close this one. The notice
// never changes the NIC.
type enabledBootROMNIC struct {
	MAC     string
	Enabled string
}

// nicsWithoutROMDisabled lists interfaces that already exist but do not set
// rom enabled to no. A definition that cannot be parsed, and a guest with no
// interface, are not marked. Any model is listed, because the backlog asks
// for every existing NIC rather than virtio only. The result never changes a
// NIC.
func nicsWithoutROMDisabled(domainXML string) []enabledBootROMNIC {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Interfaces []struct {
				MAC struct {
					Address string `xml:"address,attr"`
				} `xml:"mac"`
				ROM struct {
					Enabled string `xml:"enabled,attr"`
				} `xml:"rom"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []enabledBootROMNIC
	for _, iface := range domain.Devices.Interfaces {
		value := strings.ToLower(strings.TrimSpace(iface.ROM.Enabled))
		if value == "no" {
			continue
		}
		out = append(out, enabledBootROMNIC{
			MAC:     strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
			Enabled: value,
		})
	}
	return out
}
