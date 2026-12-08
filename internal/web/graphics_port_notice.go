package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// graphicsWithoutPort reports that a readable definition has at least one
// graphics console whose port is present but not a whole number. The console
// then has no fixed port. An omitted port is assigned when the guest starts
// and is not marked. The graphics type and listen type are separate notices
// and are not consulted here. A guest with no graphics console is not
// marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing port. The result never changes the
// console.
func graphicsWithoutPort(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Port *string `xml:"port,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Graphics) == 0 {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Port == nil {
			continue
		}
		value := strings.TrimSpace(*graphics.Port)
		if value == "" {
			return true
		}
		if _, err := strconv.ParseUint(value, 10, 32); err != nil {
			return true
		}
	}
	return false
}
