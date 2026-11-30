package web

import (
	"encoding/xml"
	"strings"
)

// hypervClockNotice names a hypervclock timer that is not explicitly on, or
// records that the readable clock has no hypervclock timer at all. The
// notice only compares the timer and never changes it.
type hypervClockNotice struct {
	Name    string
	Present string
}

// missingHypervClock reports that a readable definition does not turn
// hypervclock on. Unlike kvmclock, a hypervclock timer is on only when
// present is yes. A clock with no hypervclock timer, or one whose present
// is anything other than yes, is marked. A definition that cannot be parsed,
// or one with no clock element, is not marked, so a lookup failure is not
// shown as a missing hypervclock. The result never changes the timer.
func missingHypervClock(xmlText string) *hypervClockNotice {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Clock *struct {
			Timers []struct {
				Name    string `xml:"name,attr"`
				Present string `xml:"present,attr"`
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
		if !strings.EqualFold(strings.TrimSpace(timer.Name), "hypervclock") {
			continue
		}
		present := strings.TrimSpace(timer.Present)
		if strings.EqualFold(present, "yes") {
			return nil
		}
		name := strings.TrimSpace(timer.Name)
		if name == "" {
			name = "hypervclock"
		}
		return &hypervClockNotice{Name: name, Present: present}
	}
	return &hypervClockNotice{}
}
