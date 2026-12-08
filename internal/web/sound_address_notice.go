package web

import (
	"encoding/xml"
	"strings"
)

// missingSoundAddress is a sound device whose address does not name a bus
// slot. The device then has no recognizable address. The model notice is
// separate and does not fill this one. The notice only names the card and
// never changes it.
type missingSoundAddress struct {
	Model string
}

// soundsWithoutAddress lists sound devices that do not fill address type.
// A known model does not count as an address. A definition that cannot be
// parsed, and a guest with no sound device, are not marked. The result
// never changes the sound device.
func soundsWithoutAddress(domainXML string) []missingSoundAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Sounds []struct {
				Model   string `xml:"model,attr"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"sound"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingSoundAddress
	for _, sound := range domain.Devices.Sounds {
		if strings.TrimSpace(sound.Address.Type) != "" {
			continue
		}
		out = append(out, missingSoundAddress{Model: strings.TrimSpace(sound.Model)})
	}
	return out
}
