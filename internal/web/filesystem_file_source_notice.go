package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutFileSource reports that a readable definition has at
// least one filesystem whose source file attribute is present but blank or
// not an absolute path. The file-backed shared directory then has no usable
// source file. A source without a file attribute is not marked, even when
// its directory or volume name is also blank. The filesystem source notice
// is not consulted here. A guest with no filesystem is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an invalid file source. The result never changes the
// filesystem.
func filesystemsWithoutFileSource(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				Source *struct {
					File *string `xml:"file,attr"`
				} `xml:"source"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.Source == nil || filesystem.Source.File == nil {
			continue
		}
		value := strings.TrimSpace(*filesystem.Source.File)
		if value == "" || !strings.HasPrefix(value, "/") {
			return true
		}
	}
	return false
}
