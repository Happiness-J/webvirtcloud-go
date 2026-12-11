package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceLabelSize is an nvdimm whose target label size is
// present but empty or not a non-negative integer. Persistent memory then
// has no usable label size. A device that omits the label element is not
// marked, and other memory models are not marked. The memory device size
// notice is separate and is not consulted here. The notice only names the
// device and never changes memory.
type missingMemoryDeviceLabelSize struct {
	Model string
}

// memoryDevicesWithoutLabelSize lists nvdimm devices that fill target label
// size without a non-negative integer. A device that omits the label
// element, a device of another model, and a guest with no memory device, are
// not marked. A known target size does not count as the label size. A label
// size on a nested child, or on another device, is not this value. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an unusable label size. The result never changes memory and never
// returns the label size.
func memoryDevicesWithoutLabelSize(domainXML string) []missingMemoryDeviceLabelSize {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Target *struct {
					Label *struct {
						Size *string `xml:"size"`
					} `xml:"label"`
				} `xml:"target"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceLabelSize
	for _, device := range domain.Devices.Memory {
		if !strings.EqualFold(strings.TrimSpace(device.Model), "nvdimm") || device.Target == nil || device.Target.Label == nil || device.Target.Label.Size == nil {
			continue
		}
		if nonNegativeIntegerAttr(device.Target.Label.Size) {
			continue
		}
		out = append(out, missingMemoryDeviceLabelSize{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
