package web

import (
	"encoding/xml"
	"strings"
)

// missingCPUPeriodQuota reports that a readable definition does not set
// both period and quota under cputune. vCPUs then compete on the default
// scheduler period. The domain shares value is a separate notice and is
// not consulted here. A per-vCPU scheduler entry does not stand in for
// the domain period and quota. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a missing period. The
// result never changes CPU.
func missingCPUPeriodQuota(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			Period *struct{} `xml:"period"`
			Quota  *struct{} `xml:"quota"`
		} `xml:"cputune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.CPUTune != nil && parsed.CPUTune.Period != nil && parsed.CPUTune.Quota != nil {
		return false
	}
	return true
}
