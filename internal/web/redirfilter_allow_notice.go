package web

import (
	"encoding/xml"
	"strings"
)

// redirfiltersWithoutAllow reports that a readable definition has a USB
// redirection filter rule whose allow attribute is missing, blank, or not
// yes or no. The rule then has no usable allow or deny action. A filter with
// no usbdev rule is not marked. A guest with no redirection filter is not
// marked. The redirection startup policy is a separate notice and is not
// consulted here. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid action. The result never changes
// the device.
func redirfiltersWithoutAllow(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filters []struct {
				Rules []struct {
					Allow *string `xml:"allow,attr"`
				} `xml:"usbdev"`
			} `xml:"redirfilter"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"yes": true, "no": true}
	for _, filter := range parsed.Devices.Filters {
		for _, rule := range filter.Rules {
			if rule.Allow == nil || !known[strings.ToLower(strings.TrimSpace(*rule.Allow))] {
				return true
			}
		}
	}
	return false
}
