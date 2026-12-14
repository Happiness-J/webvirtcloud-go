package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

// usbVendorPattern matches a USB vendor identifier of one to four hexadecimal
// digits, with an optional 0x prefix, as accepted by the libvirt usbId type.
var usbVendorPattern = regexp.MustCompile(`(?i)^(0x)?[0-9a-f]{1,4}$`)

// redirfiltersWithoutVendor reports that a readable definition has a USB
// redirection filter rule whose vendor attribute is present but empty, not one
// to four hexadecimal digits (an optional 0x prefix is allowed), and not -1.
// The rule then has no usable USB vendor filter. A usbdev rule without a
// vendor attribute is not marked. A filter with no usbdev rule is not marked.
// A guest with no redirection filter is not marked. The filter class is a
// separate notice and is not consulted here. A definition that cannot be
// parsed is not marked, so a lookup failure is not shown as an invalid vendor.
// The result never changes the device.
func redirfiltersWithoutVendor(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filters []struct {
				Rules []struct {
					Vendor *string `xml:"vendor,attr"`
				} `xml:"usbdev"`
			} `xml:"redirfilter"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, filter := range parsed.Devices.Filters {
		for _, rule := range filter.Rules {
			if rule.Vendor == nil {
				continue
			}
			value := strings.TrimSpace(*rule.Vendor)
			if value == "-1" || usbVendorPattern.MatchString(value) {
				continue
			}
			return true
		}
	}
	return false
}
