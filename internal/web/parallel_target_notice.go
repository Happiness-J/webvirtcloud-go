package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// parallelsWithoutTarget reports that a readable definition has at least one
// parallel device whose target port is present but not a whole number. The
// port then has no usable number. An omitted port is the implicit zero and
// is not marked. The parallel type is a separate notice and is not consulted
// here. A guest with no parallel device is not marked. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as a
// missing target. The result never changes the port.
func parallelsWithoutTarget(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Parallels []struct {
				Target struct {
					Port *string `xml:"port,attr"`
				} `xml:"target"`
			} `xml:"parallel"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Parallels) == 0 {
		return false
	}
	for _, parallel := range parsed.Devices.Parallels {
		if parallel.Target.Port == nil {
			continue
		}
		value := strings.TrimSpace(*parallel.Target.Port)
		if value == "" {
			return true
		}
		if _, err := strconv.ParseUint(value, 10, 32); err != nil {
			return true
		}
	}
	return false
}
