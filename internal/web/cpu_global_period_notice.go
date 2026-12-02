package web

import (
	"encoding/xml"
	"strings"
)

// missingCPUGlobalPeriod reports that a readable definition does not set
// both global_period and global_quota under cputune. The whole guest then
// competes on the default scheduler period. The per-vCPU period and quota,
// and the domain shares value, are separate notices and are not consulted
// here. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing global period. The result never
// changes CPU.
func missingCPUGlobalPeriod(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			GlobalPeriod *struct{} `xml:"global_period"`
			GlobalQuota  *struct{} `xml:"global_quota"`
		} `xml:"cputune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.CPUTune != nil && parsed.CPUTune.GlobalPeriod != nil && parsed.CPUTune.GlobalQuota != nil {
		return false
	}
	return true
}
