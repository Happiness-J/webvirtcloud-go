package web

import (
	"encoding/xml"
	"strings"
)

// memoryDevicesWithoutSizeUnit reports that a readable definition has at
// least one memory device with a target size whose unit is blank or not a
// known unit. Hot-plugged memory then has no usable size unit. A device
// without a size element is not marked; that is the separate missing-size
// notice. The model, target node, and address are not consulted here. A
// guest with no memory device is not marked. A definition that cannot be
// parsed is not marked, so a lookup failure is not shown as an invalid
// unit. The result never changes memory.
func memoryDevicesWithoutSizeUnit(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Memory []struct {
				Target struct {
					Size *struct {
						Unit string `xml:"unit,attr"`
					} `xml:"size"`
				} `xml:"target"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{
		"b": true, "bytes": true,
		"kb": true, "k": true, "kib": true,
		"mb": true, "m": true, "mib": true,
		"gb": true, "g": true, "gib": true,
		"tb": true, "t": true, "tib": true,
	}
	for _, device := range parsed.Devices.Memory {
		if device.Target.Size != nil && !known[strings.ToLower(strings.TrimSpace(device.Target.Size.Unit))] {
			return true
		}
	}
	return false
}
