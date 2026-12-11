package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceDiscard is a memory device whose discard attribute is
// present but empty or not yes or no. Hot-plugged memory then has no usable
// discard switch. A device that omits discard is not marked. The memory
// device size notice is separate and is not consulted here. The notice only
// names the device and never changes memory.
type missingMemoryDeviceDiscard struct {
	Model string
}

// memoryDevicesWithoutDiscard lists memory devices that fill discard without
// yes or no. A device that omits discard, and a guest with no memory device,
// are not marked. A known size does not count as the discard switch. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an unusable discard switch. The result never changes memory.
func memoryDevicesWithoutDiscard(domainXML string) []missingMemoryDeviceDiscard {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model   string  `xml:"model,attr"`
				Discard *string `xml:"discard,attr"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceDiscard
	for _, device := range domain.Devices.Memory {
		if device.Discard == nil || yesNoAttribute(device.Discard) {
			continue
		}
		out = append(out, missingMemoryDeviceDiscard{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
