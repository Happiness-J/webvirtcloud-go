package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDevicePagePerVQ is a memory device whose driver page_per_vq
// attribute is present but empty or not on or off. Hot-plugged memory then
// has no usable per-queue paging switch. A driver that omits page_per_vq is
// not marked. The memory device driver packed notice is separate and is not
// consulted here. The notice only names the model and never changes memory.
type missingMemoryDevicePagePerVQ struct {
	Model string
}

// memoryDevicesWithoutPagePerVQ lists memory devices that fill driver
// page_per_vq without on or off. A device that omits page_per_vq, and a
// guest with no memory device, are not marked. A packed switch does not
// count as the per-queue paging switch. A page_per_vq attribute on a nested
// child, or on another device, is not this value. A definition that cannot
// be parsed is not marked, so a lookup failure is not shown as an unusable
// switch. The result never changes memory and never returns the page_per_vq
// value.
func memoryDevicesWithoutPagePerVQ(domainXML string) []missingMemoryDevicePagePerVQ {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					PagePerVQ *string `xml:"page_per_vq,attr"`
				} `xml:"driver"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDevicePagePerVQ
	for _, device := range domain.Devices.Memory {
		if device.Driver == nil || device.Driver.PagePerVQ == nil || onOffAttribute(device.Driver.PagePerVQ) {
			continue
		}
		out = append(out, missingMemoryDevicePagePerVQ{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
