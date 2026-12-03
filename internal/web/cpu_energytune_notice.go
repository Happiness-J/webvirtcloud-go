package web

import (
	"encoding/xml"
	"strings"
)

// missingEnergyTune reports that a readable definition has no energytune
// entry under cputune. Energy use then has no monitoring group. CPU cache
// allocation and memory bandwidth allocation are separate notices and are
// not consulted here. An entry counts only when it names a vCPU set and a
// RAPL package. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a missing monitor. The result never
// changes CPU.
func missingEnergyTune(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			EnergyTunes []struct {
				VCPUs    string `xml:"vcpus,attr"`
				Packages []struct {
					ID string `xml:"id,attr"`
				} `xml:"rapl"`
			} `xml:"energytune"`
		} `xml:"cputune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.CPUTune == nil {
		return true
	}
	for _, tune := range parsed.CPUTune.EnergyTunes {
		if strings.TrimSpace(tune.VCPUs) == "" {
			continue
		}
		for _, pkg := range tune.Packages {
			if strings.TrimSpace(pkg.ID) != "" {
				return false
			}
		}
	}
	return true
}
