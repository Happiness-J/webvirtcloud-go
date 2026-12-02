package web

import (
	"encoding/xml"
	"strings"
)

// missingVCPUSched reports that a readable definition has no vcpusched
// entry under cputune. vCPUs then queue on the default scheduler policy.
// Domain shares and the period/quota pair are separate notices and are
// not consulted here. An entry counts only when it names both the vCPU
// set and a scheduler. A definition that cannot be parsed is not marked,
// so a lookup failure is not shown as a missing policy. The result never
// changes CPU.
func missingVCPUSched(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			VCPUScheds []struct {
				VCPUs     string `xml:"vcpus,attr"`
				Scheduler string `xml:"scheduler,attr"`
			} `xml:"vcpusched"`
		} `xml:"cputune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.CPUTune == nil {
		return true
	}
	for _, entry := range parsed.CPUTune.VCPUScheds {
		if strings.TrimSpace(entry.VCPUs) != "" && strings.TrimSpace(entry.Scheduler) != "" {
			return false
		}
	}
	return true
}
