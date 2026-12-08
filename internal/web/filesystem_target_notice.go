package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutTarget reports that a readable definition has at least
// one filesystem whose target dir is blank. The shared directory then has
// no guest-side target. The filesystem type is a separate notice and is not
// consulted here. A guest with no filesystem is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// a missing target. The result never changes the device.
func filesystemsWithoutTarget(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				Target struct {
					Dir string `xml:"dir,attr"`
				} `xml:"target"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Filesystems) == 0 {
		return false
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if strings.TrimSpace(filesystem.Target.Dir) == "" {
			return true
		}
	}
	return false
}
