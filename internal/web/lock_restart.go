package web

import "encoding/xml"

// lockWillNotRestart marks a VM whose on_lockfailure action is not restart.
// The libvirt default when the element is absent is poweroff, which does not
// bring the guest back, so a missing action is marked. A definition that
// cannot be read or parsed is not marked. The result never changes the action.
func lockWillNotRestart(xmlText string) bool {
	if xmlText == "" {
		return false
	}
	var parsed struct {
		OnLockFailure string `xml:"on_lockfailure"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	return parsed.OnLockFailure != "restart"
}
