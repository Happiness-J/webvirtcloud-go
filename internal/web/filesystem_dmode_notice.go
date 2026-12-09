package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutDirectoryMode reports that a readable definition has
// at least one filesystem with a target dmode attribute that is blank or
// not a three- or four-digit octal permission. The shared directory then
// has no usable directory permission. A target without a dmode attribute
// is not marked. The file permission is not consulted here. A guest with
// no filesystem is not marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an invalid directory
// permission. The result never changes the filesystem.
func filesystemsWithoutDirectoryMode(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				Target *struct {
					Dmode *string `xml:"dmode,attr"`
				} `xml:"target"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.Target == nil || filesystem.Target.Dmode == nil {
			continue
		}
		if !octalFileMode(*filesystem.Target.Dmode) {
			return true
		}
	}
	return false
}
