package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceSourceNode is a memory device whose source nodemask
// element is present but empty. Hot-plugged memory then has no usable source
// node. A device that omits nodemask is not marked. The target node notice
// is separate and is not consulted here. The notice only names the device
// and never changes memory.
type missingMemoryDeviceSourceNode struct {
	Model string
}

// memoryDevicesWithoutSourceNode lists memory devices that fill source
// nodemask without a value. A device that omits nodemask, and a guest with
// no memory device, are not marked. A known target node does not count as
// the source node. A nodemask on a nested child, or on another device, is
// not this value. Any non-blank value is usable; this notice does not judge
// the node set. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an empty source node. The result never
// changes memory and never returns the nodemask.
func memoryDevicesWithoutSourceNode(domainXML string) []missingMemoryDeviceSourceNode {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Source *struct {
					NodeMask *string `xml:"nodemask"`
				} `xml:"source"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceSourceNode
	for _, device := range domain.Devices.Memory {
		if device.Source == nil || device.Source.NodeMask == nil || strings.TrimSpace(*device.Source.NodeMask) != "" {
			continue
		}
		out = append(out, missingMemoryDeviceSourceNode{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
