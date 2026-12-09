package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutUsageUnit reports that a readable definition has at
// least one filesystem whose source usage attribute is present but whose
// unit is blank or not a known capacity unit. The memory-backed shared
// directory then has no usable usage unit. A source without a usage
// attribute is not marked, even when its unit is blank or unknown. The
// filesystem source notice is not consulted here. A guest with no
// filesystem is not marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an invalid usage unit. The
// result never changes the filesystem.
func filesystemsWithoutUsageUnit(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				Source *struct {
					Usage *string `xml:"usage,attr"`
					Unit  string  `xml:"unit,attr"`
				} `xml:"source"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]struct{}{
		"b": {}, "bytes": {},
		"k": {}, "kb": {}, "kib": {},
		"m": {}, "mb": {}, "mib": {},
		"g": {}, "gb": {}, "gib": {},
		"t": {}, "tb": {}, "tib": {},
		"p": {}, "pb": {}, "pib": {},
		"e": {}, "eb": {}, "eib": {},
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.Source == nil || filesystem.Source.Usage == nil {
			continue
		}
		unit := strings.ToLower(strings.TrimSpace(filesystem.Source.Unit))
		if _, ok := known[unit]; !ok {
			return true
		}
	}
	return false
}
