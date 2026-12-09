package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutGidMap reports that a readable definition has at least
// one filesystem whose idmap gid element is present, but start, target, or
// count is blank or not a non-negative integer. The mount-style share then
// has no usable group mapping. A filesystem without a gid element is not
// marked. The filesystem user mapping notice is not consulted here. A guest
// with no filesystem is not marked. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an invalid group mapping.
// The result never changes the filesystem.
func filesystemsWithoutGidMap(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				IDMap *struct {
					GID *struct {
						Start  *string `xml:"start,attr"`
						Target *string `xml:"target,attr"`
						Count  *string `xml:"count,attr"`
					} `xml:"gid"`
				} `xml:"idmap"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.IDMap == nil || filesystem.IDMap.GID == nil {
			continue
		}
		gid := filesystem.IDMap.GID
		if !nonNegativeIntegerAttr(gid.Start) || !nonNegativeIntegerAttr(gid.Target) || !nonNegativeIntegerAttr(gid.Count) {
			return true
		}
	}
	return false
}
