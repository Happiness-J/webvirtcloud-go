package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// controllersWithoutIndex reports that a readable definition has at least
// one controller whose index attribute is present but not a whole number.
// The controller then has no usable index. An omitted index is the implicit
// zero and is not marked. The controller type is a separate notice and is
// not consulted here. A guest with no controller is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as a
// missing index. The result never changes the controller.
func controllersWithoutIndex(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Controllers []struct {
				Index *string `xml:"index,attr"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Controllers) == 0 {
		return false
	}
	for _, controller := range parsed.Devices.Controllers {
		if controller.Index == nil {
			continue
		}
		value := strings.TrimSpace(*controller.Index)
		if value == "" {
			return true
		}
		if _, err := strconv.ParseUint(value, 10, 32); err != nil {
			return true
		}
	}
	return false
}
