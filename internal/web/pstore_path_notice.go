package web

import (
	"encoding/xml"
	"path"
	"strings"
)

// pstoresWithoutPath reports that a readable definition has at least one
// pstore whose path attribute is missing, blank, or not an absolute path.
// A guest with no pstore is not marked. A backend or size unit on the same
// store does not count as this path. A path on a nested child, or on
// another device, is not this value. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an unusable path. The
// result never changes persistent storage and never returns the path.
func pstoresWithoutPath(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	var domain struct {
		Devices struct {
			Pstores []struct {
				Path *string `xml:"path,attr"`
			} `xml:"pstore"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return false
	}
	for _, store := range domain.Devices.Pstores {
		if !absolutePstorePath(store.Path) {
			return true
		}
	}
	return false
}

func absolutePstorePath(value *string) bool {
	if value == nil {
		return false
	}
	text := *value
	return text != "" && text == strings.TrimSpace(text) && path.IsAbs(text) && !strings.ContainsAny(text, "\r\n")
}
