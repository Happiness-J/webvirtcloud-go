package web

import (
	"encoding/xml"
	"strings"
)

// missingInputAddress is an input device whose address does not name a bus
// slot. The keyboard or pointer then has no recognizable address. The type
// and bus notices are separate and do not fill this one. The notice only
// names the device and never changes it.
type missingInputAddress struct {
	Label string
}

// inputsWithoutAddress lists input devices that do not fill address type.
// A known type or bus does not count as an address. A definition that cannot
// be parsed, and a guest with no input device, are not marked. The result
// never changes the device.
func inputsWithoutAddress(domainXML string) []missingInputAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Inputs []struct {
				Type    string `xml:"type,attr"`
				Bus     string `xml:"bus,attr"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"input"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingInputAddress
	for _, input := range domain.Devices.Inputs {
		if strings.TrimSpace(input.Address.Type) != "" {
			continue
		}
		label := strings.TrimSpace(input.Type)
		if bus := strings.TrimSpace(input.Bus); bus != "" {
			if label != "" {
				label += " · "
			}
			label += bus
		}
		out = append(out, missingInputAddress{Label: label})
	}
	return out
}
