package web

import (
	"encoding/xml"
	"strings"
)

// pstoresWithoutSizeUnit reports that a readable definition has at least one
// pstore with a size element whose unit is blank or not a known capacity
// unit. A store that omits the unit attribute, and a guest with no pstore,
// are not marked. A shared-memory size unit does not count as this value. A
// unit on a nested child, or on another device, is not this value. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an unusable size unit. The result never changes persistent
// storage and never returns the unit value.
func pstoresWithoutSizeUnit(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	var domain struct {
		Devices struct {
			Pstores []struct {
				Size *struct {
					Unit *string `xml:"unit,attr"`
				} `xml:"size"`
			} `xml:"pstore"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return false
	}
	for _, store := range domain.Devices.Pstores {
		if store.Size != nil && store.Size.Unit != nil && !knownMemoryCapacityUnit(*store.Size.Unit) {
			return true
		}
	}
	return false
}
