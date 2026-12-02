package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryHardLimit reports that a readable definition has no
// hard_limit under memtune. The guest can still grow until it fills the
// host. The current-versus-maximum memory comparison is a separate notice
// and is not consulted here. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a missing hard limit. The
// result never changes memory.
func missingMemoryHardLimit(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		MemTune *struct {
			HardLimit *struct{} `xml:"hard_limit"`
		} `xml:"memtune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.MemTune != nil && parsed.MemTune.HardLimit != nil {
		return false
	}
	return true
}
