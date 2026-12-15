package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

// usbVersionPattern matches a USB device version of one or two major digits, a
// dot, and one or two minor digits, as accepted by the libvirt usbVersion type.
var usbVersionPattern = regexp.MustCompile(`^[0-9]{1,2}\.[0-9]{1,2}$`)

// redirfiltersWithoutVersion reports that a readable definition has a USB
// redirection filter rule whose version attribute is present but empty, not one
// or two major digits plus one or two minor digits, and not -1. The rule then
// has no usable USB version filter. A usbdev rule without a version attribute
// is not marked. A filter with no usbdev rule is not marked. A guest with no
// redirection filter is not marked. The filter product is a separate notice and
// is not consulted here. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid version. The result never changes
// the device.
func redirfiltersWithoutVersion(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filters []struct {
				Rules []struct {
					Version *string `xml:"version,attr"`
				} `xml:"usbdev"`
			} `xml:"redirfilter"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, filter := range parsed.Devices.Filters {
		for _, rule := range filter.Rules {
			if rule.Version == nil {
				continue
			}
			value := strings.TrimSpace(*rule.Version)
			if value == "-1" || usbVersionPattern.MatchString(value) {
				continue
			}
			return true
		}
	}
	return false
}
