package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDevicePageSizeUnit is a memory device whose source pagesize
// is present but whose unit is blank or not a known capacity unit. Hot-plug
// memory then has no usable page-size unit. A pagesize that omits unit is
// not marked. The memory device source page size notice is separate and is
// not consulted here. The notice only names the model and never changes
// memory.
type missingMemoryDevicePageSizeUnit struct {
	Model string
}

// memoryDevicesWithoutPageSizeUnit lists memory devices that fill source
// pagesize without a known capacity unit. A device that omits pagesize or
// its unit attribute, and a guest with no memory device, are not marked. A
// known source page size or alignment unit does not count as the page-size
// unit. A unit on a nested child, or on another device, is not this value.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an unusable page-size unit. The result never changes memory
// and never returns the unit value.
func memoryDevicesWithoutPageSizeUnit(domainXML string) []missingMemoryDevicePageSizeUnit {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Source *struct {
					PageSize *struct {
						Unit *string `xml:"unit,attr"`
					} `xml:"pagesize"`
				} `xml:"source"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDevicePageSizeUnit
	for _, device := range domain.Devices.Memory {
		if device.Source == nil || device.Source.PageSize == nil || device.Source.PageSize.Unit == nil || knownMemoryCapacityUnit(*device.Source.PageSize.Unit) {
			continue
		}
		out = append(out, missingMemoryDevicePageSizeUnit{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
