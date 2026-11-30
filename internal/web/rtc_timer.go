package web

import (
	"encoding/xml"
	"strings"
)

// rtcTimerNotice names the RTC timer when it is still present and its
// tick policy is not catchup. The notice only compares the timer and never
// changes it.
type rtcTimerNotice struct {
	Name       string
	TickPolicy string
}

// openRTC reports that a readable definition still has the RTC timer on
// without tickpolicy="catchup". libvirt leaves RTC present unless the
// definition explicitly sets present="no", so a missing present attribute
// counts as still on. A blank or other tick policy is not catchup. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an open RTC. The result never changes the timer.
func openRTC(xmlText string) *rtcTimerNotice {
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
		if !strings.EqualFold(strings.TrimSpace(timer.Name), "rtc") {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(timer.Present), "no") {
			return nil
		}
		policy := strings.TrimSpace(timer.TickPolicy)
		if strings.EqualFold(policy, "catchup") {
			return nil
		}
		name := strings.TrimSpace(timer.Name)
		if name == "" {
			name = "rtc"
		}
		return &rtcTimerNotice{Name: name, TickPolicy: policy}
	}
	return nil
}
