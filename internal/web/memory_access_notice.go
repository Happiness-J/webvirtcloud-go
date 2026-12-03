package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryAccess reports that a readable definition has no access
// mode under memoryBacking. Guest memory then uses the default access
// mode. Disabling shared pages is a separate notice and is not consulted
// here. An access mode counts only when it is shared or private. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing mode. The result never changes memory.
func missingMemoryAccess(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		MemoryBacking *struct {
			Access struct {
				Mode string `xml:"mode,attr"`
			} `xml:"access"`
		} `xml:"memoryBacking"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.MemoryBacking == nil {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(parsed.MemoryBacking.Access.Mode)) {
	case "shared", "private":
		return false
	default:
		return true
	}
}
