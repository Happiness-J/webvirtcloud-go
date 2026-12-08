package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryTargetNode is a memory device whose target does not name a
// guest NUMA node. Hot-plugged memory then has no target node. The model
// notice is separate and does not fill this one. The notice only names the
// device and never changes it.
type missingMemoryTargetNode struct {
	Model string
}

// memoryDevicesWithoutTargetNode lists memory devices that do not fill
// target node. A known model does not count as a target node. A definition
// that cannot be parsed, and a guest with no memory device, are not marked.
// The result never changes the memory device.
func memoryDevicesWithoutTargetNode(domainXML string) []missingMemoryTargetNode {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Target struct {
					Node string `xml:"node"`
				} `xml:"target"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryTargetNode
	for _, device := range domain.Devices.Memory {
		if strings.TrimSpace(device.Target.Node) != "" {
			continue
		}
		out = append(out, missingMemoryTargetNode{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
