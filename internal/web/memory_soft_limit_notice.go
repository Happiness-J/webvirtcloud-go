package web

import (
	"encoding/xml"
	"strings"
)

// missingMemorySoftLimit reports that a readable definition has no
// soft_limit under memtune. The guest can still be left unpressured inside
// a hard ceiling. A hard_limit, a current-versus-maximum comparison, and a
// missing memory ceiling are separate notices and are not consulted here.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing soft limit. The result never changes memory.
func missingMemorySoftLimit(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		MemTune *struct {
			SoftLimit *struct{} `xml:"soft_limit"`
		} `xml:"memtune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.MemTune != nil && parsed.MemTune.SoftLimit != nil {
		return false
	}
	return true
}
