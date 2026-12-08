package web

import (
	"encoding/xml"
	"strings"
)

// missingVideoAddress is a video device whose address does not name a bus
// slot. The display then has no recognizable address. The model and bus
// notices are separate and do not fill this one. The notice only names the
// display and never changes it.
type missingVideoAddress struct {
	Model string
}

// videosWithoutAddress lists video devices that do not fill address type.
// A known model or bus does not count as an address. A definition that
// cannot be parsed, and a guest with no video device, are not marked. The
// result never changes the display.
func videosWithoutAddress(domainXML string) []missingVideoAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Type string `xml:"type,attr"`
				} `xml:"model"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingVideoAddress
	for _, video := range domain.Devices.Videos {
		if strings.TrimSpace(video.Address.Type) != "" {
			continue
		}
		out = append(out, missingVideoAddress{Model: strings.TrimSpace(video.Model.Type)})
	}
	return out
}
