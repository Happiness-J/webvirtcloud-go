package web

import (
	"encoding/xml"
	"strings"
)

// missingGraphicsAddress is a graphics console whose address does not name a
// bus slot. The console then has no recognizable address. The type, listen
// type, and port notices are separate and do not fill this one. The notice
// only names the console and never changes it.
type missingGraphicsAddress struct {
	Type string
}

// graphicsWithoutAddress lists graphics consoles that do not fill address
// type. A known graphics type, listen type, or port does not count as an
// address. A definition that cannot be parsed, and a guest with no graphics
// console, are not marked. The result never changes the console.
func graphicsWithoutAddress(domainXML string) []missingGraphicsAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Graphics []struct {
				Type    string `xml:"type,attr"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingGraphicsAddress
	for _, graphics := range domain.Devices.Graphics {
		if strings.TrimSpace(graphics.Address.Type) != "" {
			continue
		}
		out = append(out, missingGraphicsAddress{Type: strings.TrimSpace(graphics.Type)})
	}
	return out
}
