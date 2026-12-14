package web

import (
	"encoding/xml"
	"strings"
)

// pstoresWithoutBackend reports that a readable definition has at least one
// pstore whose backend attribute is present but blank or not acpi-erst. A
// store that omits the backend attribute, and a guest with no pstore, are
// not marked. A size unit on the same store does not count as this backend.
// A backend on a nested child, or on another device, is not this value. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an unusable backend. The result never changes persistent
// storage and never returns the backend value.
func pstoresWithoutBackend(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	var domain struct {
		Devices struct {
			Pstores []struct {
				Backend *string `xml:"backend,attr"`
			} `xml:"pstore"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return false
	}
	for _, store := range domain.Devices.Pstores {
		if store.Backend != nil && !acpiERSTBackend(*store.Backend) {
			return true
		}
	}
	return false
}

func acpiERSTBackend(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "acpi-erst")
}
