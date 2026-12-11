package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDevicePMEM is a memory device whose source pmem element is
// present but not empty. Persistent memory then has no usable persistence
// marker. A device that omits pmem is not marked. The source path notice is
// separate and is not consulted here. The notice only names the device,
// never shows the element content, and never changes memory.
type missingMemoryDevicePMEM struct {
	Model string
}

// memoryDevicesWithoutPMEM lists memory devices that fill source pmem with
// child content. A device that omits pmem, and a guest with no memory
// device, are not marked. A known source path does not count as pmem. A
// pmem element on a nested child, or on another device, is not this value.
// An empty element is usable. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an unusable persistence
// marker. The result never changes memory and never returns the element
// content.
func memoryDevicesWithoutPMEM(domainXML string) []missingMemoryDevicePMEM {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Source *struct {
					PMEM *struct {
						Inner string `xml:",innerxml"`
					} `xml:"pmem"`
				} `xml:"source"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDevicePMEM
	for _, device := range domain.Devices.Memory {
		if device.Source == nil || device.Source.PMEM == nil || device.Source.PMEM.Inner == "" {
			continue
		}
		out = append(out, missingMemoryDevicePMEM{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
