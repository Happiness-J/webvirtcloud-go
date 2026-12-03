package web

import (
	"encoding/xml"
	"strings"
)

// missingEmulatorSchedShares reports that a readable definition has no
// shares value on an emulatorsched entry under cputune. Emulator threads
// then queue at the default scheduler share. The domain-wide shares value
// and the emulatorsched scheduler policy are separate notices and are not
// consulted here. An entry counts when its shares attribute is filled in.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing share. The result never changes CPU.
func missingEmulatorSchedShares(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			EmulatorScheds []struct {
				Shares string `xml:"shares,attr"`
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
		if strings.TrimSpace(entry.Shares) != "" {
			return false
		}
	}
	return true
}
