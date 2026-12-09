package web

import (
	"encoding/xml"
	"strings"
	"unicode"
)

// filesystemsWithoutFileMode reports that a readable definition has at
// least one filesystem with a target fmode attribute that is blank or not
// a three- or four-digit octal permission. The shared directory then has
// no usable file permission. A target without an fmode attribute is not
// marked. The multi-device policy is not consulted here. A guest with no
// filesystem is not marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an invalid file permission.
// The result never changes the filesystem.
func filesystemsWithoutFileMode(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				Target *struct {
					Fmode *string `xml:"fmode,attr"`
				} `xml:"target"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.Target == nil || filesystem.Target.Fmode == nil {
			continue
		}
		if !octalFileMode(*filesystem.Target.Fmode) {
			return true
		}
	}
	return false
}

func octalFileMode(value string) bool {
	mode := strings.TrimSpace(value)
	if len(mode) < 3 || len(mode) > 4 {
		return false
	}
	for _, digit := range mode {
		if !unicode.IsDigit(digit) || digit > '7' {
			return false
		}
	}
	return true
}
