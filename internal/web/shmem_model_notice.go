package web

import (
	"encoding/xml"
	"strings"
)

// shmemsWithoutModel reports that a readable definition has at least one
// shared-memory device whose model type is not one of the known models.
// Shared memory then uses the default model. The shared-memory name is a
// separate notice and is not consulted here. A guest with no shared memory
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a missing model. The result never changes
// memory.
func shmemsWithoutModel(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Shmems []struct {
				Name  string `xml:"name,attr"`
				Model struct {
					Type string `xml:"type,attr"`
				} `xml:"model"`
			} `xml:"shmem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Shmems) == 0 {
		return false
	}
	known := map[string]bool{
		"ivshmem": true, "ivshmem-plain": true, "ivshmem-doorbell": true,
	}
	for _, shmem := range parsed.Devices.Shmems {
		if !known[strings.ToLower(strings.TrimSpace(shmem.Model.Type))] {
			return true
		}
	}
	return false
}
