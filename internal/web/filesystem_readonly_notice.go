package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutReadonly reports that a readable definition has at least
// one filesystem whose readonly attribute is present but not yes or no. The
// shared directory then does not say whether it is read only. Omitting
// readonly is not marked. The filesystem type and access mode are not
// consulted here. A guest with no filesystem is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// an invalid value. The result never changes the filesystem.
func filesystemsWithoutReadonly(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				Readonly *string `xml:"readonly,attr"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"yes": true, "no": true}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.Readonly != nil && !known[strings.ToLower(strings.TrimSpace(*filesystem.Readonly))] {
			return true
		}
	}
	return false
}
