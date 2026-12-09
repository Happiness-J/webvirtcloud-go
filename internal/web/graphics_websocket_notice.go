package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// graphicsWithoutWebsocket reports that a readable definition has at least
// one graphics console whose websocket attribute is present but empty or not
// -1 or a non-negative whole number. The console then has no websocket port.
// A console without the attribute is not marked. The graphics port notice is
// separate and is not consulted here. A guest with no graphics console is
// not marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing websocket. The result never changes the
// console.
func graphicsWithoutWebsocket(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Websocket *string `xml:"websocket,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Websocket == nil {
			continue
		}
		value := strings.TrimSpace(*graphics.Websocket)
		if value == "-1" {
			continue
		}
		number, err := strconv.ParseUint(value, 10, 32)
		if err != nil || strconv.FormatUint(number, 10) != value {
			return true
		}
	}
	return false
}
