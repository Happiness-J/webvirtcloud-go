package web

import (
	"encoding/xml"
	"strings"
)

// missingPVSpinlock reports that a readable definition does not turn the
// pvspinlock feature on. Left unset, a guest still exits to the host while it
// spins on a contended lock. A missing features element, or a pvspinlock
// feature that is absent, off, or not written as on, is marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as a
// disabled feature. The result never changes features and is independent of
// whether Hyper-V spinlocks are on.
func missingPVSpinlock(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			PVSpinlock *struct {
				State string `xml:"state,attr"`
			} `xml:"pvspinlock"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.PVSpinlock == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.PVSpinlock.State)) != "on"
}
