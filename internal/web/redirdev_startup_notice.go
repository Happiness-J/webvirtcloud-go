package web

import (
	"encoding/xml"
	"strings"
)

// redirdevsWithoutStartupPolicy reports that a readable definition has at
// least one USB redirection device whose startupPolicy attribute is present
// but blank or not mandatory, requisite, or optional. The device then has no
// usable startup policy. Omitting startupPolicy is not marked. The
// redirection type is not consulted here. A guest with no redirection device
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid policy. The result never changes
// the device.
func redirdevsWithoutStartupPolicy(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Redirs []struct {
				StartupPolicy *string `xml:"startupPolicy,attr"`
			} `xml:"redirdev"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"mandatory": true, "requisite": true, "optional": true}
	for _, redir := range parsed.Devices.Redirs {
		if redir.StartupPolicy != nil && !known[strings.ToLower(strings.TrimSpace(*redir.StartupPolicy))] {
			return true
		}
	}
	return false
}
