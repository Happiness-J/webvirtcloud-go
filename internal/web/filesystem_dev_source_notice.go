package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutDevSource reports that a readable definition has at
// least one filesystem whose source dev attribute is present but blank or
// not an absolute path. The block-backed shared directory then has no usable
// source device. A source without a dev attribute is not marked, even when
// its directory, volume name, or file is blank or relative. The filesystem
// source and file source notices are not consulted here. A guest with no
// filesystem is not marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an invalid block device
// source. The result never changes the filesystem.
func filesystemsWithoutDevSource(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				Source *struct {
					Dev *string `xml:"dev,attr"`
				} `xml:"source"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.Source == nil || filesystem.Source.Dev == nil {
			continue
		}
		value := strings.TrimSpace(*filesystem.Source.Dev)
		if value == "" || !strings.HasPrefix(value, "/") {
			return true
		}
	}
	return false
}
