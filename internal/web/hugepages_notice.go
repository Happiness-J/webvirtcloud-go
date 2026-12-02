package web

import (
	"encoding/xml"
	"strings"
)

// missingHugepages reports that a readable definition has no hugepages
// element under memoryBacking. Guest memory then stays on ordinary pages.
// The memory limit and the balloon are separate notices and are not
// consulted here. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as missing hugepages. The result never
// changes memory.
func missingHugepages(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		MemoryBacking *struct {
			Hugepages *struct{} `xml:"hugepages"`
		} `xml:"memoryBacking"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.MemoryBacking != nil && parsed.MemoryBacking.Hugepages != nil {
		return false
	}
	return true
}
