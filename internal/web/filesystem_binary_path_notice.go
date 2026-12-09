package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutBinaryPath reports that a readable definition has at
// least one filesystem whose binary path attribute is present but blank or
// not an absolute path. The shared directory then has no usable helper
// binary. A binary element without a path attribute is not marked. The
// filesystem sandbox notice is not consulted here. A guest with no
// filesystem is not marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an invalid binary path. The
// result never changes the filesystem.
func filesystemsWithoutBinaryPath(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				Binary *struct {
					Path *string `xml:"path,attr"`
				} `xml:"binary"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.Binary == nil || filesystem.Binary.Path == nil {
			continue
		}
		path := strings.TrimSpace(*filesystem.Binary.Path)
		if path == "" || !strings.HasPrefix(path, "/") {
			return true
		}
	}
	return false
}
