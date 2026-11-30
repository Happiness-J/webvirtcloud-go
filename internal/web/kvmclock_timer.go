package web

import (
	"encoding/xml"
	"strings"
)

// kvmClockNotice names a kvmclock timer that is not turned on, or records
// that the readable clock has no kvmclock timer at all. The notice only
// compares the timer and never changes it.
type kvmClockNotice struct {
	Name string
}

// missingKVMClock reports that a readable definition does not turn kvmclock
// on. libvirt leaves a timer present unless the definition explicitly sets
// present="no", so a kvmclock timer without present="no" is already on.
// A clock with no kvmclock timer, or one explicitly disabled, is marked.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing kvmclock. The result never changes the timer.
func missingKVMClock(xmlText string) *kvmClockNotice {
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
		if !strings.EqualFold(strings.TrimSpace(timer.Name), "kvmclock") {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(timer.Present), "no") {
			name := strings.TrimSpace(timer.Name)
			if name == "" {
				name = "kvmclock"
			}
			return &kvmClockNotice{Name: name}
		}
		return nil
	}
	return &kvmClockNotice{}
}
