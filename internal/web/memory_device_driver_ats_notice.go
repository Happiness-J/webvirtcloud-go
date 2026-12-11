package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceDriverATS is a memory device whose driver ats
// attribute is present but empty or not on or off. Hot-plugged memory then
// has no usable address translation services switch. A driver that omits
// ats is not marked. The memory device driver IOMMU notice is separate and
// is not consulted here. The notice only names the model and never changes
// memory.
type missingMemoryDeviceDriverATS struct {
	Model string
}

// memoryDevicesWithoutDriverATS lists memory devices that fill driver ats
// without on or off. A device that omits ats, and a guest with no memory
// device, are not marked. An IOMMU switch does not count as the address
// translation services switch. An ats attribute on a nested child, or on
// another device, is not this value. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an unusable switch. The
// result never changes memory and never returns the ats value.
func memoryDevicesWithoutDriverATS(domainXML string) []missingMemoryDeviceDriverATS {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					ATS *string `xml:"ats,attr"`
				} `xml:"driver"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceDriverATS
	for _, device := range domain.Devices.Memory {
		if device.Driver == nil || device.Driver.ATS == nil || onOffAttribute(device.Driver.ATS) {
			continue
		}
		out = append(out, missingMemoryDeviceDriverATS{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
