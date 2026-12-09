package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutDriverFormat reports that a readable definition has at
// least one filesystem with a driver format attribute that is blank or not
// a known storage format. The shared directory then has no usable driver
// format. A driver without a format attribute is not marked. The driver
// queue is not consulted here. A guest with no filesystem is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an invalid format. The result never changes the filesystem.
func filesystemsWithoutDriverFormat(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				Driver *struct {
					Format *string `xml:"format,attr"`
				} `xml:"driver"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{
		"raw": true, "dir": true, "bochs": true, "cloop": true, "cow": true,
		"dmg": true, "iso": true, "qcow": true, "qcow2": true, "qed": true,
		"vmdk": true, "vpc": true, "vdi": true, "fat": true, "vhd": true,
		"ploop": true, "luks": true,
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.Driver == nil || filesystem.Driver.Format == nil {
			continue
		}
		if !known[strings.ToLower(strings.TrimSpace(*filesystem.Driver.Format))] {
			return true
		}
	}
	return false
}
