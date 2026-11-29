package web

import "encoding/xml"

// poweroffWillNotRestart marks a VM whose on_poweroff action is not restart.
// The libvirt default when the element is absent is destroy, which does not
// start the guest again, so a missing action is marked. A definition that
// cannot be read or parsed is not marked. The result never changes the action.
func poweroffWillNotRestart(xmlText string) bool {
	if xmlText == "" {
		return false
	}
	var parsed struct {
		OnPoweroff string `xml:"on_poweroff"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	return parsed.OnPoweroff != "restart"
}
