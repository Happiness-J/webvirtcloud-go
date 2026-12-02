package web

import (
	"encoding/xml"
	"strings"
)

// unlockedGuestMemory reports that a readable definition has no locked
// element under memoryBacking. Guest memory may still be swapped out.
// Hugepages and nosharepages are separate notices and are not consulted
// here. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as unlocked memory. The result never changes memory.
func unlockedGuestMemory(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		MemoryBacking *struct {
			Locked *struct{} `xml:"locked"`
		} `xml:"memoryBacking"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.MemoryBacking != nil && parsed.MemoryBacking.Locked != nil {
		return false
	}
	return true
}
