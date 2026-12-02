package web

import (
	"encoding/xml"
	"strings"
)

// sharedGuestPages reports that a readable definition has no nosharepages
// element under memoryBacking. Guest pages may still be merged and shared.
// Hugepages are a separate notice and are not consulted here. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// shared pages. The result never changes memory.
func sharedGuestPages(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		MemoryBacking *struct {
			NoSharePages *struct{} `xml:"nosharepages"`
		} `xml:"memoryBacking"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.MemoryBacking != nil && parsed.MemoryBacking.NoSharePages != nil {
		return false
	}
	return true
}
