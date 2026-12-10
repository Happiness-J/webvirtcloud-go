package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutP2P reports that a readable definition has at least one
// graphics console whose p2p attribute is present but blank or not yes or
// no. The console then has no usable peer-to-peer switch. A graphics console
// without a p2p attribute is not marked. The separate graphics bus-address
// notice is not consulted here. A guest with no graphics console is not
// marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an invalid peer-to-peer switch. The result never
// changes the console.
func graphicsWithoutP2P(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				P2P *string `xml:"p2p,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.P2P == nil {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(*graphics.P2P)) {
		case "yes", "no":
		default:
			return true
		}
	}
	return false
}
