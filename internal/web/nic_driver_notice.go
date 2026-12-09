package web

import (
	"encoding/xml"
	"strings"
)

// missingNICDriver is an interface that does not name a driver. The NIC then
// has no driver name. The model and target notices are separate and do not
// fill this one. The notice only names the interface and never changes it.
type missingNICDriver struct {
	Label string
}

// nicsWithoutDriver lists interfaces that already exist but do not fill
// driver name. A known model, target, or connection type does not count as
// the driver. A definition that cannot be parsed, and a guest with no
// interface, are not marked. The result never changes a NIC.
func nicsWithoutDriver(domainXML string) []missingNICDriver {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Interfaces []struct {
				Type   string `xml:"type,attr"`
				Driver struct {
					Name string `xml:"name,attr"`
				} `xml:"driver"`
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
	var out []missingNICDriver
	for _, iface := range domain.Devices.Interfaces {
		if strings.TrimSpace(iface.Driver.Name) != "" {
			continue
		}
		label := strings.TrimSpace(iface.MAC.Address)
		if label == "" {
			label = strings.TrimSpace(iface.Model.Type)
		}
		if label == "" {
			label = strings.TrimSpace(iface.Type)
		}
		out = append(out, missingNICDriver{Label: label})
	}
	return out
}
