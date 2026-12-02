package web

import (
	"encoding/xml"
	"strings"
)

// missingEmulatorPin reports that a readable definition has no emulatorpin
// under cputune. The QEMU emulator thread can then run on any host CPU.
// Domain shares, period, quota, and per-vCPU pins are separate notices and
// are not consulted here. A definition that cannot be parsed is not marked,
// so a lookup failure is not shown as a missing pin. The result never
// changes CPU.
func missingEmulatorPin(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			EmulatorPin *struct {
				CPUSet string `xml:"cpuset,attr"`
			} `xml:"emulatorpin"`
		} `xml:"cputune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.CPUTune != nil && parsed.CPUTune.EmulatorPin != nil && strings.TrimSpace(parsed.CPUTune.EmulatorPin.CPUSet) != "" {
		return false
	}
	return true
}
