package web

import (
	"encoding/xml"
	"strings"
)

// missingNICAlias is an interface that does not name an alias. The NIC then
// has no recognizable alias. The model and address notices are separate and
// do not fill this one. The notice only names the interface and never
// changes it.
type missingNICAlias struct {
	Label string
}

// nicsWithoutAlias lists interfaces that already exist but do not fill alias
// name. A known model or address does not count as the alias. A definition
// that cannot be parsed, and a guest with no interface, are not marked. The
// result never changes a NIC.
func nicsWithoutAlias(domainXML string) []missingNICAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Interfaces []struct {
				Type  string `xml:"type,attr"`
				Alias struct {
					Name string `xml:"name,attr"`
				} `xml:"alias"`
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
	var out []missingNICAlias
	for _, iface := range domain.Devices.Interfaces {
		if strings.TrimSpace(iface.Alias.Name) != "" {
			continue
		}
		label := strings.TrimSpace(iface.MAC.Address)
		if label == "" {
			label = strings.TrimSpace(iface.Model.Type)
		}
		if label == "" {
			label = strings.TrimSpace(iface.Type)
		}
		out = append(out, missingNICAlias{Label: label})
	}
	return out
}
