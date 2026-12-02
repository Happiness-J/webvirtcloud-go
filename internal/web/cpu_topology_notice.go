package web

import (
	"encoding/xml"
	"strings"
)

// blankCPUTopology is a CPU element that does not name sockets, cores, and
// threads. CPU mode, the feature check, and the performance counters are
// separate notices and are not consulted here. A guest with no cpu element
// is not marked. The result never changes the CPU.
type blankCPUTopology struct{}

// cpuWithoutTopology reports that a readable definition has a cpu element
// but does not fill its topology. A missing cpu element, and a definition
// that cannot be parsed, are not marked. A topology element counts as filled
// in even when one of its counts is blank, because the element itself is
// present. The result never changes the CPU.
func cpuWithoutTopology(xmlText string) *blankCPUTopology {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		CPU *struct {
			Topology *struct {
				Sockets string `xml:"sockets,attr"`
				Cores   string `xml:"cores,attr"`
				Threads string `xml:"threads,attr"`
			} `xml:"topology"`
		} `xml:"cpu"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	if parsed.CPU == nil || parsed.CPU.Topology != nil {
		return nil
	}
	return &blankCPUTopology{}
}
