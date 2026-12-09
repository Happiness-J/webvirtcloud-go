package web

import (
	"encoding/xml"
	"strings"
)

// missingNICTarget is an interface that does not name a guest-side device.
// The NIC then has no target. The connection type and model notices are
// separate and do not fill this one. The notice only names the interface
// and never changes it.
type missingNICTarget struct {
	Label string
}

// nicsWithoutTarget lists interfaces that already exist but do not fill
// target dev. A known connection type or model does not count as the
// target. A definition that cannot be parsed, and a guest with no
// interface, are not marked. The result never changes a NIC.
func nicsWithoutTarget(domainXML string) []missingNICTarget {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Interfaces []struct {
				Type   string `xml:"type,attr"`
				Target struct {
					Dev string `xml:"dev,attr"`
				} `xml:"target"`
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
	var out []missingNICTarget
	for _, iface := range domain.Devices.Interfaces {
		if strings.TrimSpace(iface.Target.Dev) != "" {
			continue
		}
		label := strings.TrimSpace(iface.MAC.Address)
		if label == "" {
			label = strings.TrimSpace(iface.Model.Type)
		}
		if label == "" {
			label = strings.TrimSpace(iface.Type)
		}
		out = append(out, missingNICTarget{Label: label})
	}
	return out
}
