package web

import (
	"encoding/xml"
	"strings"
)

// redirdevsWithoutBus reports that a readable definition has at least one
// USB redirection device whose bus attribute is present but is not usb. The
// redirection then does not name the USB bus. An omitted bus is the implicit
// usb bus and is not marked. The redirection type is a separate notice and
// is not consulted here. A guest with no redirection device is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as a missing bus. The result never changes the device.
func redirdevsWithoutBus(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Redirs []struct {
				Bus *string `xml:"bus,attr"`
			} `xml:"redirdev"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Redirs) == 0 {
		return false
	}
	for _, redir := range parsed.Devices.Redirs {
		if redir.Bus == nil {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(*redir.Bus), "usb") {
			return true
		}
	}
	return false
}
