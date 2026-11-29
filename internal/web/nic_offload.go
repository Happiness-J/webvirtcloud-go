package web

import (
	"encoding/xml"
	"strings"
)

// openOffloadNIC is a virtio NIC that still leaves host or guest offload
// enabled. Libvirt treats a missing host or guest element, and any state
// other than off, as offload still on. The notice never changes offload.
type openOffloadNIC struct {
	MAC   string
	Sides []string
}

func (n openOffloadNIC) Label() string {
	return strings.Join(n.Sides, "、")
}

func virtioNICsWithOpenOffload(domainXML string) []openOffloadNIC {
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
					Host *struct {
						State string `xml:"state,attr"`
					} `xml:"host"`
					Guest *struct {
						State string `xml:"state,attr"`
					} `xml:"guest"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []openOffloadNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		var sides []string
		if iface.Driver.Host == nil || !strings.EqualFold(strings.TrimSpace(iface.Driver.Host.State), "off") {
			sides = append(sides, "host")
		}
		if iface.Driver.Guest == nil || !strings.EqualFold(strings.TrimSpace(iface.Driver.Guest.State), "off") {
			sides = append(sides, "guest")
		}
		if len(sides) == 0 {
			continue
		}
		out = append(out, openOffloadNIC{
			MAC:   strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
			Sides: sides,
		})
	}
	return out
}
