package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutHardLimit reports that a readable definition has at
// least one filesystem with a space_hard_limit element whose value is blank
// or not a non-negative integer. The shared directory then has no usable
// space hard limit. A filesystem without a space_hard_limit element is not
// marked. The directory permission is not consulted here. A guest with no
// filesystem is not marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an invalid hard limit. The
// result never changes the filesystem.
func filesystemsWithoutHardLimit(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				HardLimit *string `xml:"space_hard_limit"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.HardLimit == nil {
			continue
		}
		if !validNonNegativeInteger(*filesystem.HardLimit) {
			return true
		}
	}
	return false
}
