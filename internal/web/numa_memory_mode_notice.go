package web

import (
	"encoding/xml"
	"strings"
)

// missingNUMAMemoryMode reports that a readable definition names a NUMA
// nodeset on numatune memory but does not name a placement mode. Memory
// placement then stays at the default policy. Whether the guest has any
// NUMA binding is a separate notice and is not consulted here. A guest
// without a nodeset is not marked. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as a missing mode. The
// result never changes memory.
func missingNUMAMemoryMode(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		NUMATune *struct {
			Memory struct {
				Mode    string `xml:"mode,attr"`
				NodeSet string `xml:"nodeset,attr"`
			} `xml:"memory"`
		} `xml:"numatune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.NUMATune == nil {
		return false
	}
	if strings.TrimSpace(parsed.NUMATune.Memory.NodeSet) == "" {
		return false
	}
	return strings.TrimSpace(parsed.NUMATune.Memory.Mode) == ""
}
