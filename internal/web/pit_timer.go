package web

import (
	"encoding/xml"
	"strings"
)

// pitTimerNotice names the PIT timer when it is still present and its
// tick policy is not discard. The notice only compares the timer and never
// changes it.
type pitTimerNotice struct {
	Name       string
	TickPolicy string
}

// openPIT reports that a readable definition still has the PIT timer on
// without tickpolicy="discard". libvirt leaves PIT present unless the
// definition explicitly sets present="no", so a missing present attribute
// counts as still on. A definition that cannot be parsed is not marked, so
// a lookup failure is not shown as an open PIT. The result never changes
// the timer.
func openPIT(xmlText string) *pitTimerNotice {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Clock *struct {
			Timers []struct {
				Name       string `xml:"name,attr"`
				Present    string `xml:"present,attr"`
				TickPolicy string `xml:"tickpolicy,attr"`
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
		if !strings.EqualFold(strings.TrimSpace(timer.Name), "pit") {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(timer.Present), "no") {
			return nil
		}
		policy := strings.TrimSpace(timer.TickPolicy)
		if strings.EqualFold(policy, "discard") {
			return nil
		}
		name := strings.TrimSpace(timer.Name)
		if name == "" {
			name = "pit"
		}
		return &pitTimerNotice{Name: name, TickPolicy: policy}
	}
	return nil
}
