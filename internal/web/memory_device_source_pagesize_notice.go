package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceSourcePageSize is a memory device whose source
// pagesize element is present but empty or not a non-negative integer.
// Hot-plugged memory then has no usable source page size. A device that
// omits pagesize is not marked. The memory device size notice is separate
// and is not consulted here. The notice only names the device and never
// changes memory.
type missingMemoryDeviceSourcePageSize struct {
	Model string
}

// memoryDevicesWithoutSourcePageSize lists memory devices that fill source
// pagesize without a non-negative integer. A device that omits pagesize,
// and a guest with no memory device, are not marked. A known target size
// does not count as the source page size. A pagesize on a nested child, or
// on another device, is not this value. A definition that cannot be parsed
// is not marked, so a lookup failure is not shown as an unusable page size.
// The result never changes memory and never returns the page size.
func memoryDevicesWithoutSourcePageSize(domainXML string) []missingMemoryDeviceSourcePageSize {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Source *struct {
					PageSize *string `xml:"pagesize"`
				} `xml:"source"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceSourcePageSize
	for _, device := range domain.Devices.Memory {
		if device.Source == nil || device.Source.PageSize == nil || nonNegativeIntegerAttr(device.Source.PageSize) {
			continue
		}
		out = append(out, missingMemoryDeviceSourcePageSize{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
