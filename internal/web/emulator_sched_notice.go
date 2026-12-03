package web

import (
	"encoding/xml"
	"strings"
)

// missingEmulatorSched reports that a readable definition has no
// emulatorsched entry under cputune. QEMU emulator threads then queue on
// the default scheduler policy. The vCPU scheduler and the emulator
// period and quota are separate notices and are not consulted here. An
// entry counts only when it names a scheduler. A definition that cannot
// be parsed is not marked, so a lookup failure is not shown as a missing
// policy. The result never changes CPU.
func missingEmulatorSched(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			EmulatorScheds []struct {
				Scheduler string `xml:"scheduler,attr"`
			} `xml:"emulatorsched"`
		} `xml:"cputune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.CPUTune == nil {
		return true
	}
	for _, entry := range parsed.CPUTune.EmulatorScheds {
		if strings.TrimSpace(entry.Scheduler) != "" {
			return false
		}
	}
	return true
}
