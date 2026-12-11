package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceAlignSize is a memory device whose source alignsize
// element is present but empty or not a non-negative integer. Persistent
// memory then has no usable alignment size. A device that omits alignsize
// is not marked. The source page size notice is separate and is not
// consulted here. The notice only names the device and never changes memory.
type missingMemoryDeviceAlignSize struct {
	Model string
}

// memoryDevicesWithoutAlignSize lists memory devices that fill source
// alignsize without a non-negative integer. A device that omits alignsize,
// and a guest with no memory device, are not marked. A known source page
// size does not count as the alignment size. An alignsize on a nested
// child, or on another device, is not this value. A definition that cannot
// be parsed is not marked, so a lookup failure is not shown as an unusable
// alignment size. The result never changes memory and never returns the
// alignment size.
func memoryDevicesWithoutAlignSize(domainXML string) []missingMemoryDeviceAlignSize {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Source *struct {
					AlignSize *string `xml:"alignsize"`
				} `xml:"source"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceAlignSize
	for _, device := range domain.Devices.Memory {
		if device.Source == nil || device.Source.AlignSize == nil || nonNegativeIntegerAttr(device.Source.AlignSize) {
			continue
		}
		out = append(out, missingMemoryDeviceAlignSize{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
