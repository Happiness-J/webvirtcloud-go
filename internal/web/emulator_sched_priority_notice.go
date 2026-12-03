package web

import (
	"encoding/xml"
	"strings"
)

// missingEmulatorSchedPriority reports that a readable definition uses
// fifo or rr on an emulatorsched entry but does not set its priority. A
// realtime policy then has no priority. The scheduler policy and the
// emulator thread share are separate notices and are not consulted here.
// Batch and idle policies do not take a priority and are not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing priority. The result never changes CPU.
func missingEmulatorSchedPriority(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			EmulatorScheds []struct {
				Scheduler string `xml:"scheduler,attr"`
				Priority  string `xml:"priority,attr"`
			} `xml:"emulatorsched"`
		} `xml:"cputune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.CPUTune == nil {
		return false
	}
	for _, entry := range parsed.CPUTune.EmulatorScheds {
		switch strings.ToLower(strings.TrimSpace(entry.Scheduler)) {
		case "fifo", "rr":
			if strings.TrimSpace(entry.Priority) == "" {
				return true
			}
		}
	}
	return false
}
