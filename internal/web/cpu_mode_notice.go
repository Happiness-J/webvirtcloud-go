package web

import (
	"encoding/xml"
	"strings"
)

// cpuModeNotice is the configured CPU mode when it is not host-passthrough.
// The notice only compares the mode and never changes it.
type cpuModeNotice struct {
	Mode string
}

// defaultCPUMode reports that a readable definition is not using
// host-passthrough. An empty mode and custom are both marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// a default mode. The result never changes the CPU mode.
func defaultCPUMode(xmlText string) *cpuModeNotice {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		CPU *struct {
			Mode string `xml:"mode,attr"`
		} `xml:"cpu"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	mode := "default"
	if parsed.CPU != nil {
		mode = strings.ToLower(strings.TrimSpace(parsed.CPU.Mode))
		if mode == "" {
			mode = "default"
		}
	}
	if mode == "host-passthrough" {
		return nil
	}
	return &cpuModeNotice{Mode: mode}
}
