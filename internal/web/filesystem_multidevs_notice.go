package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutMultidevs reports that a readable definition has at
// least one filesystem with a target multidevs attribute that is blank or
// not default, remap, forbid, or warn. The shared directory then has no
// usable multi-device policy. A target without a multidevs attribute is
// not marked. The write policy is not consulted here. A guest with no
// filesystem is not marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an invalid multi-device
// policy. The result never changes the filesystem.
func filesystemsWithoutMultidevs(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				Target *struct {
					Multidevs *string `xml:"multidevs,attr"`
				} `xml:"target"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	allowed := map[string]struct{}{
		"default": {},
		"remap":   {},
		"forbid":  {},
		"warn":    {},
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.Target == nil || filesystem.Target.Multidevs == nil {
			continue
		}
		value := strings.ToLower(strings.TrimSpace(*filesystem.Target.Multidevs))
		if _, ok := allowed[value]; !ok {
			return true
		}
	}
	return false
}
