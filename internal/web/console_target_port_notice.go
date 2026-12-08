package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// consolesWithoutTargetPort reports that a readable definition has at least
// one text console whose target port is present but not a whole number. The
// console then has no usable port number. An omitted port is the implicit
// zero and is not marked. The console target type is a separate notice and
// is not consulted here. A guest with no text console is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing port. The result never changes the console.
func consolesWithoutTargetPort(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Consoles []struct {
				Target struct {
					Port *string `xml:"port,attr"`
				} `xml:"target"`
			} `xml:"console"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Consoles) == 0 {
		return false
	}
	for _, console := range parsed.Devices.Consoles {
		if console.Target.Port == nil {
			continue
		}
		value := strings.TrimSpace(*console.Target.Port)
		if value == "" {
			return true
		}
		if _, err := strconv.ParseUint(value, 10, 32); err != nil {
			return true
		}
	}
	return false
}
