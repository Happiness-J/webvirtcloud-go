package web

import (
	"encoding/xml"
	"strings"
)

// missingNICVirtualPort is an interface that does not name a virtual port
// type. The NIC then has no virtual port. The connection type notice is
// separate and does not fill this one. The notice only names the interface
// and never changes it.
type missingNICVirtualPort struct {
	Label string
}

// nicsWithoutVirtualPort lists interfaces that already exist but do not fill
// virtualport type. A known connection type, model, or target does not count
// as the virtual port. A definition that cannot be parsed, and a guest with
// no interface, are not marked. The result never changes a NIC.
func nicsWithoutVirtualPort(domainXML string) []missingNICVirtualPort {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Interfaces []struct {
				Type        string `xml:"type,attr"`
				VirtualPort struct {
					Type string `xml:"type,attr"`
				} `xml:"virtualport"`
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
	var out []missingNICVirtualPort
	for _, iface := range domain.Devices.Interfaces {
		if strings.TrimSpace(iface.VirtualPort.Type) != "" {
			continue
		}
		label := strings.TrimSpace(iface.MAC.Address)
		if label == "" {
			label = strings.TrimSpace(iface.Model.Type)
		}
		if label == "" {
			label = strings.TrimSpace(iface.Type)
		}
		out = append(out, missingNICVirtualPort{Label: label})
	}
	return out
}
