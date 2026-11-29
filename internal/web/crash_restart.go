package web

import "encoding/xml"

// crashWillNotRestart marks a VM whose on_crash action is not restart.
// The libvirt default when the element is absent is destroy, which does not
// bring the guest back, so a missing action is marked. A definition that
// cannot be read or parsed is not marked. The result never changes the action.
func crashWillNotRestart(xmlText string) bool {
	if xmlText == "" {
		return false
	}
	var parsed struct {
		OnCrash string `xml:"on_crash"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	return parsed.OnCrash != "restart"
}
