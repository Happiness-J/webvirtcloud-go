package web

import (
	"encoding/xml"
	"strings"
)

// missingEmulatorPeriod reports that a readable definition does not set
// both emulator_period and emulator_quota under cputune. QEMU emulator
// threads then compete on the default scheduler period. The domain
// global period and the per-vCPU period and quota are separate notices
// and are not consulted here. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a missing emulator period.
// The result never changes CPU.
func missingEmulatorPeriod(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			EmulatorPeriod *struct{} `xml:"emulator_period"`
			EmulatorQuota  *struct{} `xml:"emulator_quota"`
		} `xml:"cputune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.CPUTune != nil && parsed.CPUTune.EmulatorPeriod != nil && parsed.CPUTune.EmulatorQuota != nil {
		return false
	}
	return true
}
