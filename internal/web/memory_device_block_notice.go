package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceBlock is a virtio-mem device whose target block is
// present but empty or not a non-negative integer. Hot-plugged memory then
// has no usable block size. A target that omits block is not marked, and
// other memory models are not marked. The memory device size notice is
// separate and is not consulted here. The notice only names the device and
// never changes memory.
type missingMemoryDeviceBlock struct {
	Model string
}

// memoryDevicesWithoutBlock lists virtio-mem devices that fill target block
// without a non-negative integer. A device that omits block, a device of
// another model, and a guest with no memory device, are not marked. A known
// size does not count as the block size. A definition that cannot be parsed
// is not marked, so a lookup failure is not shown as an unusable block size.
// The result never changes memory.
func memoryDevicesWithoutBlock(domainXML string) []missingMemoryDeviceBlock {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Target *struct {
					Block *string `xml:"block"`
				} `xml:"target"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceBlock
	for _, device := range domain.Devices.Memory {
		if !strings.EqualFold(strings.TrimSpace(device.Model), "virtio-mem") || device.Target == nil || device.Target.Block == nil {
			continue
		}
		if nonNegativeIntegerAttr(device.Target.Block) {
			continue
		}
		out = append(out, missingMemoryDeviceBlock{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
