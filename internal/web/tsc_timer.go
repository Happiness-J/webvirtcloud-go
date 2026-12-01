package web

import (
	"encoding/xml"
	"strings"
)

// tscTimerNotice names a tsc timer whose mode is not paravirt. The notice
// only compares the timer and never changes it.
type tscTimerNotice struct {
	Name string
	Mode string
}

// missingTSCParavirt reports that a readable definition has a clock timer
// named tsc whose mode is not written as paravirt. Left unset, timestamp
// counting stays on the default path. A clock with no tsc timer is not
// marked, and a definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a default timer path. The result never changes the
// timer and is independent of whether kvmclock is present.
func missingTSCParavirt(xmlText string) *tscTimerNotice {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Clock *struct {
			Timers []struct {
				Name string `xml:"name,attr"`
				Mode string `xml:"mode,attr"`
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
		mode := strings.TrimSpace(timer.Mode)
		if strings.EqualFold(mode, "paravirt") {
			return nil
		}
		name := strings.TrimSpace(timer.Name)
		if name == "" {
			name = "tsc"
		}
		return &tscTimerNotice{Name: name, Mode: mode}
	}
	return nil
}
