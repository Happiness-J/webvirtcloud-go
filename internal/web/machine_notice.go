package web

import (
	"encoding/xml"
	"strings"
)

// machineNotice is a machine type that is not Q35. The notice only compares
// the current definition and never changes the machine type.
type machineNotice struct {
	Machine string
}

// legacyMachineType reports that a readable definition uses a machine type
// other than Q35. Missing or unreadable definitions are not listed.
func legacyMachineType(xmlText string) *machineNotice {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		OS struct {
			Type struct {
				Machine string `xml:"machine,attr"`
			} `xml:"type"`
		} `xml:"os"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	machine := strings.TrimSpace(parsed.OS.Type.Machine)
	if machine == "" {
		return nil
	}
	lower := strings.ToLower(machine)
	if strings.HasPrefix(lower, "pc-q35") || lower == "q35" {
		return nil
	}
	return &machineNotice{Machine: machine}
}
