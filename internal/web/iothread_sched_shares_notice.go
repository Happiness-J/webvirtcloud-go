package web

import (
	"encoding/xml"
	"strings"
)

// missingIOThreadSchedShares reports that a readable definition has no
// shares value on an iothreadsched entry under cputune. Individual IO
// threads then queue at the default scheduler share. The domain-wide
// shares value and the iothreadsched scheduler policy are separate notices
// and are not consulted here. An entry counts when its shares attribute is
// filled in. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing share. The result never changes CPU.
func missingIOThreadSchedShares(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			IOThreadScheds []struct {
				Shares string `xml:"shares,attr"`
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
		if strings.TrimSpace(entry.Shares) != "" {
			return false
		}
	}
	return true
}
