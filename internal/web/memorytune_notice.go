package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryTune reports that a readable definition has no memorytune
// entry under cputune. Memory bandwidth is then left unallocated. A memory
// hard limit and a CPU cache allocation are separate notices and are not
// consulted here. An entry counts only when it names both a vCPU set and a
// node bandwidth. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a missing allocation. The result never
// changes memory.
func missingMemoryTune(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			MemoryTunes []struct {
				VCPUs string `xml:"vcpus,attr"`
				Nodes []struct {
					ID        string `xml:"id,attr"`
					Bandwidth string `xml:"bandwidth,attr"`
				} `xml:"node"`
			} `xml:"memorytune"`
		} `xml:"cputune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.CPUTune == nil {
		return true
	}
	for _, tune := range parsed.CPUTune.MemoryTunes {
		if strings.TrimSpace(tune.VCPUs) == "" {
			continue
		}
		for _, node := range tune.Nodes {
			if strings.TrimSpace(node.ID) != "" && strings.TrimSpace(node.Bandwidth) != "" {
				return false
			}
		}
	}
	return true
}
