package web

import (
	"encoding/xml"
	"strings"
	"unicode"
)

// filesystemsWithoutUidMap reports that a readable definition has at least
// one filesystem whose idmap uid element is present, but start, target, or
// count is blank or not a non-negative integer. The mount-style share then
// has no usable user mapping. A filesystem without a uid element is not
// marked. The filesystem binary path notice is not consulted here. A guest
// with no filesystem is not marked. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an invalid user mapping.
// The result never changes the filesystem.
func filesystemsWithoutUidMap(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				IDMap *struct {
					UID *struct {
						Start  *string `xml:"start,attr"`
						Target *string `xml:"target,attr"`
						Count  *string `xml:"count,attr"`
					} `xml:"uid"`
				} `xml:"idmap"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.IDMap == nil || filesystem.IDMap.UID == nil {
			continue
		}
		uid := filesystem.IDMap.UID
		if !nonNegativeIntegerAttr(uid.Start) || !nonNegativeIntegerAttr(uid.Target) || !nonNegativeIntegerAttr(uid.Count) {
			return true
		}
	}
	return false
}

func nonNegativeIntegerAttr(value *string) bool {
	if value == nil {
		return false
	}
	text := strings.TrimSpace(*value)
	if text == "" {
		return false
	}
	for _, r := range text {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}
