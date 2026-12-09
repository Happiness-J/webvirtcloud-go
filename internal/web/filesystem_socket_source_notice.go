package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutSocketSource reports that a readable definition has at
// least one filesystem whose source socket attribute is present but blank or
// not an absolute path. The mount-backed shared directory then has no usable
// source socket. A source without a socket attribute is not marked, even when
// its directory, volume name, file, or block device is blank or relative.
// The filesystem source, file source, and block device source notices are
// not consulted here. A guest with no filesystem is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// an invalid socket source. The result never changes the filesystem.
func filesystemsWithoutSocketSource(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				Source *struct {
					Socket *string `xml:"socket,attr"`
				} `xml:"source"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.Source == nil || filesystem.Source.Socket == nil {
			continue
		}
		value := strings.TrimSpace(*filesystem.Source.Socket)
		if value == "" || !strings.HasPrefix(value, "/") {
			return true
		}
	}
	return false
}
