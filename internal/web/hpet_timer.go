package web

import (
	"encoding/xml"
	"strings"
)

// hpetTimerNotice names the HPET timer when it is still present.
// The notice only compares the timer and never changes it.
type hpetTimerNotice struct {
	Name string
}

// openHPET reports that a readable definition still has the HPET timer on.
// libvirt leaves HPET present unless the definition explicitly sets
// present="no", so a missing present attribute counts as still on. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an open HPET. The result never changes the timer.
func openHPET(xmlText string) *hpetTimerNotice {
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
		if !strings.EqualFold(strings.TrimSpace(timer.Name), "hpet") {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(timer.Present), "no") {
			return nil
		}
		name := strings.TrimSpace(timer.Name)
		if name == "" {
			name = "hpet"
		}
		return &hpetTimerNotice{Name: name}
	}
	return nil
}
