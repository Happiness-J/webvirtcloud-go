package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutWritePolicy reports that a readable definition has at
// least one filesystem with a driver wrpolicy attribute that is blank or
// not immediate. The shared directory then has no usable write policy. A
// driver without a wrpolicy attribute is not marked. The driver type is
// not consulted here. A guest with no filesystem is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an invalid write policy. The result never changes the
// filesystem.
func filesystemsWithoutWritePolicy(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				Driver *struct {
					WritePolicy *string `xml:"wrpolicy,attr"`
				} `xml:"driver"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.Driver == nil || filesystem.Driver.WritePolicy == nil {
			continue
		}
		if strings.ToLower(strings.TrimSpace(*filesystem.Driver.WritePolicy)) != "immediate" {
			return true
		}
	}
	return false
}
