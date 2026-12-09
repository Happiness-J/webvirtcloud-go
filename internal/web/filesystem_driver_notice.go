package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutDriver reports that a readable definition has at least
// one filesystem with a driver element whose type is blank or not path,
// handle, loop, nbd, or virtiofs. The shared directory then has no usable
// driver. A filesystem without a driver element is not marked. The
// filesystem type is not consulted here. A guest with no filesystem is not
// marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an invalid driver. The result never changes the
// filesystem.
func filesystemsWithoutDriver(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				Driver *struct {
					Type string `xml:"type,attr"`
				} `xml:"driver"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{
		"path": true, "handle": true, "loop": true, "nbd": true, "virtiofs": true,
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.Driver != nil && !known[strings.ToLower(strings.TrimSpace(filesystem.Driver.Type))] {
			return true
		}
	}
	return false
}
