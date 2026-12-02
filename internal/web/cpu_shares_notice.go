package web

import (
	"encoding/xml"
	"strings"
)

// missingCPUShares reports that a readable definition has no shares value
// under cputune. vCPUs then compete at the default scheduler share. CPU
// topology, feature checks, and PMU are separate notices and are not
// consulted here. A per-vCPU weight does not stand in for the domain
// share. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing share. The result never changes CPU.
func missingCPUShares(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			Shares *struct{} `xml:"shares"`
		} `xml:"cputune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.CPUTune != nil && parsed.CPUTune.Shares != nil {
		return false
	}
	return true
}
