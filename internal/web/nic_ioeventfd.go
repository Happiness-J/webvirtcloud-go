package web

import (
	"encoding/xml"
	"strings"
)

// openIOEventFDNIC is a virtio NIC whose driver still uses an event file
// descriptor. Libvirt treats a missing ioeventfd, and any value other than
// off, as the descriptor still open. Event index is a different setting and
// does not close this one. The notice never changes the NIC.
type openIOEventFDNIC struct {
	MAC       string
	IOEventFD string
}

// virtioNICsWithoutIOEventFDOff lists virtio NICs whose driver ioeventfd
// attribute is not off. A definition that cannot be parsed, and a guest with
// no virtio NIC, are not marked. Non-virtio NICs are not listed. The result
// never changes a NIC.
func virtioNICsWithoutIOEventFDOff(domainXML string) []openIOEventFDNIC {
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
					IOEventFD string `xml:"ioeventfd,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []openIOEventFDNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(iface.Driver.IOEventFD))
		if value == "off" {
			continue
		}
		out = append(out, openIOEventFDNIC{
			MAC:       strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
			IOEventFD: value,
		})
	}
	return out
}
