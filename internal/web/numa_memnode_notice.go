package web

import (
	"encoding/xml"
	"strings"
)

// missingNUMAMemNode reports that a readable definition has no memnode
// entry under numatune. Per-cell memory placement then stays at the
// default policy. A domain-wide memory nodeset and its mode are separate
// notices and are not consulted here. An entry counts only when it names
// a cell, a mode, and a nodeset. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as a missing node. The result
// never changes memory.
func missingNUMAMemNode(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		NUMATune *struct {
			MemNodes []struct {
				CellID  string `xml:"cellid,attr"`
				Mode    string `xml:"mode,attr"`
				NodeSet string `xml:"nodeset,attr"`
			} `xml:"memnode"`
		} `xml:"numatune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.NUMATune == nil {
		return true
	}
	for _, node := range parsed.NUMATune.MemNodes {
		if strings.TrimSpace(node.CellID) != "" && strings.TrimSpace(node.Mode) != "" && strings.TrimSpace(node.NodeSet) != "" {
			return false
		}
	}
	return true
}
