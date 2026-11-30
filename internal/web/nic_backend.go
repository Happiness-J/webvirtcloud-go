package web

import (
	"encoding/xml"
	"strings"
)

// userBackendNIC is a virtio NIC whose driver is not vhost. A missing
// driver name still uses the userspace backend. The notice never changes it.
type userBackendNIC struct {
	MAC    string
	Driver string
}

func virtioNICsWithoutVhost(domainXML string) []userBackendNIC {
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
					Name string `xml:"name,attr"`
				} `xml:"driver"`
			} `xml:"interface"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []userBackendNIC
	for _, iface := range domain.Devices.Interfaces {
		if strings.ToLower(strings.TrimSpace(iface.Model.Type)) != "virtio" {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(iface.Driver.Name))
		if name == "vhost" {
			continue
		}
		out = append(out, userBackendNIC{
			MAC:    strings.ToLower(strings.TrimSpace(iface.MAC.Address)),
			Driver: name,
		})
	}
	return out
}
