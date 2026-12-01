package web

import (
	"encoding/xml"
	"strings"
)

// tscFrequencyNotice names a tsc timer that does not state a frequency.
// The notice only compares the timer and never changes it.
type tscFrequencyNotice struct {
	Name string
}

// missingTSCFrequency reports that a readable definition has a clock timer
// named tsc whose frequency attribute is empty. Left unset, the timestamp
// counter keeps the default frequency even when mode is already paravirt.
// A clock with no tsc timer is not marked, and a definition that cannot be
// parsed is not marked, so a lookup failure is not shown as a default
// frequency. The result never changes the timer and is independent of
// whether the tsc timer mode is paravirt.
func missingTSCFrequency(xmlText string) *tscFrequencyNotice {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Clock *struct {
			Timers []struct {
				Name      string `xml:"name,attr"`
				Frequency string `xml:"frequency,attr"`
			} `xml:"timer"`
		} `xml:"clock"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	if parsed.Clock == nil {
		return nil
	}
	for _, timer := range parsed.Clock.Timers {
		if !strings.EqualFold(strings.TrimSpace(timer.Name), "tsc") {
			continue
		}
		if strings.TrimSpace(timer.Frequency) != "" {
			return nil
		}
		name := strings.TrimSpace(timer.Name)
		if name == "" {
			name = "tsc"
		}
		return &tscFrequencyNotice{Name: name}
	}
	return nil
}
