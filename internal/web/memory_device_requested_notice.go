package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceRequest is a virtio-mem device whose target requested
// amount is present but empty or not a non-negative integer. Hot-plugged
// memory then has no usable requested size. A target that omits requested is
// not marked, and other memory models are not marked. The memory device size
// notice is separate and is not consulted here. The notice only names the
// device and never changes memory.
type missingMemoryDeviceRequest struct {
	Model string
}

// memoryDevicesWithoutRequested lists virtio-mem devices that fill target
// requested without a non-negative integer. A device that omits requested, a
// device of another model, and a guest with no memory device, are not marked.
// A known size does not count as the requested amount. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as an
// unusable requested amount. The result never changes memory.
func memoryDevicesWithoutRequested(domainXML string) []missingMemoryDeviceRequest {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Target *struct {
					Requested *string `xml:"requested"`
				} `xml:"target"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceRequest
	for _, device := range domain.Devices.Memory {
		if !strings.EqualFold(strings.TrimSpace(device.Model), "virtio-mem") || device.Target == nil || device.Target.Requested == nil {
			continue
		}
		if nonNegativeIntegerAttr(device.Target.Requested) {
			continue
		}
		out = append(out, missingMemoryDeviceRequest{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
