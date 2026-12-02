package web

import (
	"encoding/xml"
	"strings"
)

// missingMemorySwapHardLimit reports that a readable definition has no
// swap_hard_limit under memtune. The guest can still swap memory out onto
// the host. A hard_limit, a locked memory backing, and a soft_limit are
// separate notices and are not consulted here. A definition that cannot be
// parsed is not marked, so a lookup failure is not shown as a missing swap
// hard limit. The result never changes memory.
func missingMemorySwapHardLimit(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		MemTune *struct {
			SwapHardLimit *struct{} `xml:"swap_hard_limit"`
		} `xml:"memtune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.MemTune != nil && parsed.MemTune.SwapHardLimit != nil {
		return false
	}
	return true
}
