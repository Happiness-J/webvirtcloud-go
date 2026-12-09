package web

import (
	"encoding/xml"
	"strings"
)

// missingBalloonAddress is a memory balloon whose address does not name a
// bus slot. The balloon then has no recognizable address. The model notice
// is separate and does not fill this one. The notice only names the balloon
// and never changes it.
type missingBalloonAddress struct {
	Model string
}

// balloonsWithoutAddress lists memory balloons that do not fill address
// type. A known model does not count as an address. A definition that
// cannot be parsed, and a guest with no memory balloon element, are not
// marked. The result never changes the balloon.
func balloonsWithoutAddress(domainXML string) []missingBalloonAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Balloons []struct {
				Model   string `xml:"model,attr"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"memballoon"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingBalloonAddress
	for _, balloon := range domain.Devices.Balloons {
		if strings.TrimSpace(balloon.Address.Type) != "" {
			continue
		}
		out = append(out, missingBalloonAddress{Model: strings.TrimSpace(balloon.Model)})
	}
	return out
}
