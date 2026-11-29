package web

import "encoding/xml"

// unboundNUMA reports whether a running VM on a multi-node host has no NUMA
// node binding. A single-node host is not marked, because memory cannot cross
// nodes there. Shut-off VMs, unreadable definitions, and unreadable topology
// stay unmarked, so a lookup failure is not shown as a missing binding. The
// result never binds, migrates, or changes placement.
func unboundNUMA(state, domainXML, capabilitiesXML string) bool {
	if state != "running" || domainXML == "" || capabilitiesXML == "" {
		return false
	}
	if numaCellCount(capabilitiesXML) < 2 {
		return false
	}
	return !domainHasNUMABinding(domainXML)
}

func numaCellCount(capabilitiesXML string) int {
	var parsed struct {
		Cells []struct {
			ID string `xml:"id,attr"`
		} `xml:"host>topology>cells>cell"`
	}
	if err := xml.Unmarshal([]byte(capabilitiesXML), &parsed); err != nil {
		return 0
	}
	return len(parsed.Cells)
}

func domainHasNUMABinding(domainXML string) bool {
	var domain struct {
		NumaTune struct {
			Memory struct {
				NodeSet string `xml:"nodeset,attr"`
			} `xml:"memory"`
			MemNodes []struct {
				NodeSet string `xml:"nodeset,attr"`
			} `xml:"memnode"`
		} `xml:"numatune"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return true
	}
	if domain.NumaTune.Memory.NodeSet != "" {
		return true
	}
	for _, node := range domain.NumaTune.MemNodes {
		if node.NodeSet != "" {
			return true
		}
	}
	return false
}
