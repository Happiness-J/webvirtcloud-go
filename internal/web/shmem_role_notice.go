package web

import (
	"encoding/xml"
	"strings"
)

// shmemsWithoutRole reports that a readable definition has at least one
// shared-memory device whose role is not master or peer. Shared memory then
// connects in the default role. The shared-memory name and model are
// separate notices and are not consulted here. A guest with no shared memory
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a missing role. The result never changes
// memory.
func shmemsWithoutRole(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Shmems []struct {
				Role string `xml:"role,attr"`
			} `xml:"shmem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Shmems) == 0 {
		return false
	}
	known := map[string]bool{"master": true, "peer": true}
	for _, shmem := range parsed.Devices.Shmems {
		if !known[strings.ToLower(strings.TrimSpace(shmem.Role))] {
			return true
		}
	}
	return false
}
