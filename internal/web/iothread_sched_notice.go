package web

import (
	"encoding/xml"
	"strings"
)

// missingIOThreadSched reports that a readable definition has no
// iothreadsched entry under cputune. QEMU IO threads then queue on the
// default scheduler policy. The vCPU scheduler, the emulator scheduler,
// and the IO-thread period and quota are separate notices and are not
// consulted here. An entry counts only when it names a scheduler and the
// IO threads it applies to. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a missing policy. The
// result never changes CPU.
func missingIOThreadSched(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			IOThreadScheds []struct {
				IOThreads string `xml:"iothreads,attr"`
				Scheduler string `xml:"scheduler,attr"`
			} `xml:"iothreadsched"`
		} `xml:"cputune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.CPUTune == nil {
		return true
	}
	for _, entry := range parsed.CPUTune.IOThreadScheds {
		if strings.TrimSpace(entry.IOThreads) != "" && strings.TrimSpace(entry.Scheduler) != "" {
			return false
		}
	}
	return true
}
