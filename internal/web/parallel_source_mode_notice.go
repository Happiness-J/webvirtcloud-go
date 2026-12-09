package web

import (
	"encoding/xml"
	"strings"
)

// parallelsWithoutSourceMode reports that a readable definition has at least
// one parallel device with a source element whose mode is blank or not bind,
// connect, or server. The port then has no usable source mode. A parallel
// device without a source element is not marked. The parallel type is not
// consulted here. A guest with no parallel device is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an invalid mode. The result never changes the port.
func parallelsWithoutSourceMode(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Parallels []struct {
				Source *struct {
					Mode string `xml:"mode,attr"`
				} `xml:"source"`
			} `xml:"parallel"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"bind": true, "connect": true, "server": true}
	for _, parallel := range parsed.Devices.Parallels {
		if parallel.Source != nil && !known[strings.ToLower(strings.TrimSpace(parallel.Source.Mode))] {
			return true
		}
	}
	return false
}
