package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceDriverIOMMU is a memory device whose driver iommu
// attribute is present but empty or not on or off. Hot-plugged memory then
// has no usable driver IOMMU switch. A driver that omits iommu is not
// marked. The memory device driver packed notice is separate and is not
// consulted here. The notice only names the model and never changes memory.
type missingMemoryDeviceDriverIOMMU struct {
	Model string
}

// memoryDevicesWithoutDriverIOMMU lists memory devices that fill driver
// iommu without on or off. A device that omits iommu, and a guest with
// no memory device, are not marked. A packed switch does not count as
// the IOMMU switch. An iommu attribute on a nested child, or on another
// device, is not this value. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an unusable IOMMU switch.
// The result never changes memory and never returns the iommu value.
func memoryDevicesWithoutDriverIOMMU(domainXML string) []missingMemoryDeviceDriverIOMMU {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					IOMMU *string `xml:"iommu,attr"`
				} `xml:"driver"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceDriverIOMMU
	for _, device := range domain.Devices.Memory {
		if device.Driver == nil || device.Driver.IOMMU == nil || onOffAttribute(device.Driver.IOMMU) {
			continue
		}
		out = append(out, missingMemoryDeviceDriverIOMMU{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
