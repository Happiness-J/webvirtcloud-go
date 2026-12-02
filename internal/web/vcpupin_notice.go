package web

import (
	"encoding/xml"
	"strings"
)

// missingVCPUPin reports that a readable definition has no vcpupin under
// cputune. Guest vCPUs can then run on any host CPU. Emulator pins, IO
// thread pins, and scheduler policy are separate notices and are not
// consulted here. An entry counts only when it names both a vCPU and a
// CPU set. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing pin. The result never changes CPU.
func missingVCPUPin(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			VCPUPins []struct {
				VCPU   string `xml:"vcpu,attr"`
				CPUSet string `xml:"cpuset,attr"`
			} `xml:"vcpupin"`
		} `xml:"cputune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.CPUTune == nil {
		return true
	}
	for _, pin := range parsed.CPUTune.VCPUPins {
		if strings.TrimSpace(pin.VCPU) != "" && strings.TrimSpace(pin.CPUSet) != "" {
			return false
		}
	}
	return true
}
