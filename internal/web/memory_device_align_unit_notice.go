package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceAlignUnit is a memory device whose source alignsize is
// present but whose unit is blank or not a known capacity unit. Persistent
// memory then has no usable alignment unit. An alignsize that omits unit is
// not marked. The memory device alignment size notice is separate and is
// not consulted here. The notice only names the model and never changes
// memory.
type missingMemoryDeviceAlignUnit struct {
	Model string
}

// memoryDevicesWithoutAlignUnit lists memory devices that fill source
// alignsize without a known capacity unit. A device that omits alignsize or
// its unit attribute, and a guest with no memory device, are not marked. A
// known alignment size or source page size does not count as the alignment
// unit. A unit on a nested child, or on another device, is not this value.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an unusable alignment unit. The result never changes memory
// and never returns the unit value.
func memoryDevicesWithoutAlignUnit(domainXML string) []missingMemoryDeviceAlignUnit {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Source *struct {
					AlignSize *struct {
						Unit *string `xml:"unit,attr"`
					} `xml:"alignsize"`
				} `xml:"source"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceAlignUnit
	for _, device := range domain.Devices.Memory {
		if device.Source == nil || device.Source.AlignSize == nil || device.Source.AlignSize.Unit == nil || knownMemoryCapacityUnit(*device.Source.AlignSize.Unit) {
			continue
		}
		out = append(out, missingMemoryDeviceAlignUnit{Model: strings.TrimSpace(device.Model)})
	}
	return out
}

func knownMemoryCapacityUnit(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "b", "bytes", "kb", "k", "kib", "mb", "m", "mib", "gb", "g", "gib", "tb", "t", "tib", "pb", "p", "pib", "eb", "e", "eib":
		return true
	default:
		return false
	}
}
