package web

import (
	"encoding/xml"
	"strings"
)

// shmemsWithoutName reports that a readable definition has at least one
// shared-memory device that does not name itself. The memory then has no
// recognizable name. The memory backing source is a separate notice and is
// not consulted here. A guest with no shared memory is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as a missing name. The result never changes memory.
func shmemsWithoutName(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Shmems []struct {
				Name string `xml:"name,attr"`
			} `xml:"shmem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Shmems) == 0 {
		return false
	}
	for _, shmem := range parsed.Devices.Shmems {
		if strings.TrimSpace(shmem.Name) == "" {
			return true
		}
	}
	return false
}
