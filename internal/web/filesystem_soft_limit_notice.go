package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutSoftLimit reports that a readable definition has at
// least one filesystem with a space_soft_limit element whose value is blank
// or not a non-negative integer. The shared directory then has no usable
// space soft limit. A filesystem without a space_soft_limit element is not
// marked. The hard limit is not consulted here. A guest with no filesystem
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid soft limit. The result never
// changes the filesystem.
func filesystemsWithoutSoftLimit(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				SoftLimit *string `xml:"space_soft_limit"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.SoftLimit == nil {
			continue
		}
		if !validNonNegativeInteger(*filesystem.SoftLimit) {
			return true
		}
	}
	return false
}
