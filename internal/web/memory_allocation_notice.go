package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryAllocation reports that a readable definition has no
// allocation mode under memoryBacking. Guest memory then uses the default
// allocation time. A hard memory limit and locked memory are separate
// notices and are not consulted here. A mode counts only when it is
// immediate or ondemand. A definition that cannot be parsed is not marked,
// so a lookup failure is not shown as a missing mode. The result never
// changes memory.
func missingMemoryAllocation(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		MemoryBacking *struct {
			Allocation struct {
				Mode string `xml:"mode,attr"`
			} `xml:"allocation"`
		} `xml:"memoryBacking"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.MemoryBacking == nil {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(parsed.MemoryBacking.Allocation.Mode)) {
	case "immediate", "ondemand":
		return false
	default:
		return true
	}
}
