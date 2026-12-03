package web

import (
	"encoding/xml"
	"strings"
)

// missingMemorySource reports that a readable definition has no source
// type under memoryBacking. Guest memory then uses the default backing
// source. Hugepages and locked memory are separate notices and are not
// consulted here. A source counts only when its type is file, anonymous,
// or memfd. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing source. The result never changes memory.
func missingMemorySource(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		MemoryBacking *struct {
			Source struct {
				Type string `xml:"type,attr"`
			} `xml:"source"`
		} `xml:"memoryBacking"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.MemoryBacking == nil {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(parsed.MemoryBacking.Source.Type)) {
	case "file", "anonymous", "memfd":
		return false
	default:
		return true
	}
}
