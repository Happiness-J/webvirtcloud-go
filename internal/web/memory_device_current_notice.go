package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceCurrent is a virtio-mem device whose target current
// amount is present but empty or not a non-negative integer. Hot-plugged
// memory then has no usable current size. A target that omits current is
// not marked, and other memory models are not marked. The memory device size
// notice is separate and is not consulted here. The notice only names the
// device and never changes memory.
type missingMemoryDeviceCurrent struct {
	Model string
}

// memoryDevicesWithoutCurrent lists virtio-mem devices that fill target
// current without a non-negative integer. A device that omits current, a
// device of another model, and a guest with no memory device, are not marked.
// A known size does not count as the current amount. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as an
// unusable current amount. The result never changes memory.
func memoryDevicesWithoutCurrent(domainXML string) []missingMemoryDeviceCurrent {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Target *struct {
					Current *string `xml:"current"`
				} `xml:"target"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceCurrent
	for _, device := range domain.Devices.Memory {
		if !strings.EqualFold(strings.TrimSpace(device.Model), "virtio-mem") || device.Target == nil || device.Target.Current == nil {
			continue
		}
		if nonNegativeIntegerAttr(device.Target.Current) {
			continue
		}
		out = append(out, missingMemoryDeviceCurrent{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
