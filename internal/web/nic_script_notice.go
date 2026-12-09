package web

import (
	"encoding/xml"
	"strings"
)

// missingNICScript is an ethernet interface that does not name a setup
// script. The NIC then has no script. The connection type is a separate
// notice and does not fill this one. Interfaces of another type are not
// included. The notice only names the interface and never changes it.
type missingNICScript struct {
	Label string
}

// nicsWithoutScript lists ethernet interfaces that do not fill script path.
// Interfaces of another type are not included. A known connection type does
// not count as the script. A definition that cannot be parsed, and a guest
// with no ethernet interface, are not marked. The result never changes a NIC.
func nicsWithoutScript(domainXML string) []missingNICScript {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Interfaces []struct {
				Type   string `xml:"type,attr"`
				Script struct {
					Path string `xml:"path,attr"`
				} `xml:"script"`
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
	var out []missingNICScript
	for _, iface := range domain.Devices.Interfaces {
		if !strings.EqualFold(strings.TrimSpace(iface.Type), "ethernet") {
			continue
		}
		if strings.TrimSpace(iface.Script.Path) != "" {
			continue
		}
		label := strings.TrimSpace(iface.MAC.Address)
		if label == "" {
			label = strings.TrimSpace(iface.Model.Type)
		}
		out = append(out, missingNICScript{Label: label})
	}
	return out
}
