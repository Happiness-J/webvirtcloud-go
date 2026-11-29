package web

import "encoding/xml"

// rebootWillNotRestart marks a VM whose on_reboot action is not restart.
// The libvirt default when the element is absent is destroy, which does not
// start the guest again after an internal reboot, so a missing action is marked.
// A definition that cannot be read or parsed is not marked. The result never
// changes the action.
func rebootWillNotRestart(xmlText string) bool {
	if xmlText == "" {
		return false
	}
	var parsed struct {
		OnReboot string `xml:"on_reboot"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	return parsed.OnReboot != "restart"
}
