package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceDynamicSlots is a virtio-mem device whose target
// dynamicMemslots attribute is present but empty or not yes or no.
// Hot-plugged memory then has no usable dynamic slot switch. A target that
// omits dynamicMemslots is not marked, and other memory models are not
// marked. The memory device model notice is separate and is not consulted
// here. The notice only names the device and never changes memory.
type missingMemoryDeviceDynamicSlots struct {
	Model string
}

// memoryDevicesWithoutDynamicSlots lists virtio-mem devices that fill target
// dynamicMemslots without yes or no. A device that omits dynamicMemslots, a
// device of another model, and a guest with no memory device, are not marked.
// A known model does not count as the dynamic slot switch. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as an
// unusable dynamic slot switch. The result never changes memory.
func memoryDevicesWithoutDynamicSlots(domainXML string) []missingMemoryDeviceDynamicSlots {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Target *struct {
					DynamicMemslots *string `xml:"dynamicMemslots,attr"`
				} `xml:"target"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceDynamicSlots
	for _, device := range domain.Devices.Memory {
		if !strings.EqualFold(strings.TrimSpace(device.Model), "virtio-mem") || device.Target == nil || device.Target.DynamicMemslots == nil {
			continue
		}
		if yesNoAttribute(device.Target.DynamicMemslots) {
			continue
		}
		out = append(out, missingMemoryDeviceDynamicSlots{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
