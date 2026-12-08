package web

import (
	"encoding/xml"
	"strings"
)

// missingRedirdevAddress is a USB redirection device whose address does not
// name a bus slot. The device then has no recognizable address. The type and
// bus notices are separate and do not fill this one. The notice only names
// the device and never changes it.
type missingRedirdevAddress struct {
	Label string
}

// redirdevsWithoutAddress lists USB redirection devices that do not fill
// address type. A known type or bus does not count as an address. A
// definition that cannot be parsed, and a guest with no redirection device,
// are not marked. The result never changes the device.
func redirdevsWithoutAddress(domainXML string) []missingRedirdevAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Redirs []struct {
				Type    string `xml:"type,attr"`
				Bus     string `xml:"bus,attr"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"redirdev"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingRedirdevAddress
	for _, redir := range domain.Devices.Redirs {
		if strings.TrimSpace(redir.Address.Type) != "" {
			continue
		}
		label := strings.TrimSpace(redir.Type)
		if bus := strings.TrimSpace(redir.Bus); bus != "" {
			if label != "" {
				label += " · "
			}
			label += bus
		}
		out = append(out, missingRedirdevAddress{Label: label})
	}
	return out
}
