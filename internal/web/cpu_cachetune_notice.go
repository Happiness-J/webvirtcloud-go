package web

import (
	"encoding/xml"
	"strings"
)

// missingCPUCacheTune reports that a readable definition has no cachetune
// entry under cputune. Last-level cache is then shared by the default
// placement. The vCPU period and quota and the vCPU pin are separate
// notices and are not consulted here. An entry counts only when it names
// both a vCPU set and a cache. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a missing allocation. The
// result never changes CPU.
func missingCPUCacheTune(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			CacheTunes []struct {
				VCPUs  string `xml:"vcpus,attr"`
				Caches []struct {
					ID    string `xml:"id,attr"`
					Level string `xml:"level,attr"`
				} `xml:"cache"`
			} `xml:"cachetune"`
		} `xml:"cputune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.CPUTune == nil {
		return true
	}
	for _, tune := range parsed.CPUTune.CacheTunes {
		if strings.TrimSpace(tune.VCPUs) == "" {
			continue
		}
		for _, cache := range tune.Caches {
			if strings.TrimSpace(cache.ID) != "" || strings.TrimSpace(cache.Level) != "" {
				return false
			}
		}
	}
	return true
}
