package web

import (
	"encoding/xml"
	"strings"
)

// missingVCPUSchedShares reports that a readable definition has no shares
// value on a vcpusched entry under cputune. Individual vCPUs then queue at
// the default scheduler share. The domain-wide shares value and the
// vcpusched scheduler policy are separate notices and are not consulted
// here. An entry counts only when it names both the vCPU set and a share.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing share. The result never changes CPU.
func missingVCPUSchedShares(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			VCPUScheds []struct {
				VCPUs  string `xml:"vcpus,attr"`
				Shares string `xml:"shares,attr"`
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
		if strings.TrimSpace(entry.VCPUs) != "" && strings.TrimSpace(entry.Shares) != "" {
			return false
		}
	}
	return true
}
