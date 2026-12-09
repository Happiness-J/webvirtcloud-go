package web

import (
	"encoding/xml"
	"strings"
)

// shmemsWithoutSizeUnit reports that a readable definition has at least one
// shared-memory device with a size element whose unit is blank or not a
// known unit. The region then has no usable size unit. A device without a
// size element is not marked; that is the separate missing-size notice. The
// name, model, and role are not consulted here. A guest with no shared
// memory is not marked. A definition that cannot be parsed is not marked,
// so a lookup failure is not shown as an invalid unit. The result never
// changes memory.
func shmemsWithoutSizeUnit(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Shmems []struct {
				Size *struct {
					Unit string `xml:"unit,attr"`
				} `xml:"size"`
			} `xml:"shmem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{
		"b": true, "bytes": true,
		"kb": true, "k": true, "kib": true,
		"mb": true, "m": true, "mib": true,
		"gb": true, "g": true, "gib": true,
		"tb": true, "t": true, "tib": true,
	}
	for _, shmem := range parsed.Devices.Shmems {
		if shmem.Size != nil && !known[strings.ToLower(strings.TrimSpace(shmem.Size.Unit))] {
			return true
		}
	}
	return false
}
