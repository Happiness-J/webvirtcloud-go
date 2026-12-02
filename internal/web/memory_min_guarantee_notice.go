package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryMinGuarantee reports that a readable definition has no
// min_guarantee under memtune. The guest can still be squeezed below a
// reserved floor. A hard_limit and a soft_limit are separate notices and
// are not consulted here. A definition that cannot be parsed is not marked,
// so a lookup failure is not shown as a missing minimum guarantee. The
// result never changes memory.
func missingMemoryMinGuarantee(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		MemTune *struct {
			MinGuarantee *struct{} `xml:"min_guarantee"`
		} `xml:"memtune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.MemTune != nil && parsed.MemTune.MinGuarantee != nil {
		return false
	}
	return true
}
