package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

// usbClassPattern matches a USB class of one or two hexadecimal digits, with
// an optional 0x prefix, as accepted by the libvirt usbClass type.
var usbClassPattern = regexp.MustCompile(`(?i)^(0x)?[0-9a-f]{1,2}$`)

// redirfiltersWithoutClass reports that a readable definition has a USB
// redirection filter rule whose class attribute is present but empty, not one
// or two hexadecimal digits (an optional 0x prefix is allowed), and not -1.
// The rule then has no usable USB class filter. A usbdev rule without a class
// attribute is not marked. A filter with no usbdev rule is not marked. A
// guest with no redirection filter is not marked. The filter allow action is
// a separate notice and is not consulted here. A definition that cannot be
// parsed is not marked, so a lookup failure is not shown as an invalid class.
// The result never changes the device.
func redirfiltersWithoutClass(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filters []struct {
				Rules []struct {
					Class *string `xml:"class,attr"`
				} `xml:"usbdev"`
			} `xml:"redirfilter"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, filter := range parsed.Devices.Filters {
		for _, rule := range filter.Rules {
			if rule.Class == nil {
				continue
			}
			value := strings.TrimSpace(*rule.Class)
			if value == "-1" || usbClassPattern.MatchString(value) {
				continue
			}
			return true
		}
	}
	return false
}
