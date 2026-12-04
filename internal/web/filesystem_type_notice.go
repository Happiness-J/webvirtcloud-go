package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutType reports that a readable definition has at least
// one filesystem whose type is not one of the known types. The shared
// directory then has no explicit connection type. The memory backing source
// is a separate notice and is not consulted here. A guest with no filesystem
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a missing type. The result never changes
// the device.
func filesystemsWithoutType(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				Type string `xml:"type,attr"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Filesystems) == 0 {
		return false
	}
	known := map[string]bool{
		"file": true, "block": true, "mount": true,
		"bind": true, "template": true, "ram": true,
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if !known[strings.ToLower(strings.TrimSpace(filesystem.Type))] {
			return true
		}
	}
	return false
}
