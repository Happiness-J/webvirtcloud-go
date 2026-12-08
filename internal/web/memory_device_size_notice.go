package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceSize is a memory device whose target does not give a
// size. Hot-plugged memory then has no size. The model and target node
// notices are separate and do not fill this one. The notice only names the
// device and never changes it.
type missingMemoryDeviceSize struct {
	Model string
}

// memoryDevicesWithoutSize lists memory devices that do not fill target
// size. A known model or target node does not count as a size. A definition
// that cannot be parsed, and a guest with no memory device, are not marked.
// The result never changes the memory device.
func memoryDevicesWithoutSize(domainXML string) []missingMemoryDeviceSize {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Target struct {
					Size string `xml:"size"`
				} `xml:"target"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceSize
	for _, device := range domain.Devices.Memory {
		if strings.TrimSpace(device.Target.Size) != "" {
			continue
		}
		out = append(out, missingMemoryDeviceSize{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
