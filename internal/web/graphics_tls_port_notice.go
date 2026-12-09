package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// graphicsWithoutTLSPort reports that a readable definition has at least one
// graphics console whose tlsPort attribute is present but empty or not a
// non-negative whole number. The console then has no secure channel port.
// A console without the attribute is not marked. The listen type notice is
// separate and is not consulted here. A guest with no graphics console is
// not marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing secure channel. The result never changes
// the console.
func graphicsWithoutTLSPort(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				TLSPort *string `xml:"tlsPort,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.TLSPort == nil {
			continue
		}
		value := strings.TrimSpace(*graphics.TLSPort)
		number, err := strconv.ParseUint(value, 10, 32)
		if err != nil || strconv.FormatUint(number, 10) != value {
			return true
		}
	}
	return false
}
