package web

import (
	"encoding/xml"
	"strings"
)

// missingMemoryDeviceAddress is a memory device whose address does not name
// a bus slot. Hot-plugged memory then has no recognizable address. The
// model, size, and target node notices are separate and do not fill this
// one. The notice only names the device and never changes it.
type missingMemoryDeviceAddress struct {
	Model string
}

// memoryDevicesWithoutAddress lists memory devices that do not fill address
// type. A known model, size, or target node does not count as an address. A
// definition that cannot be parsed, and a guest with no memory device, are
// not marked. The result never changes the memory device.
func memoryDevicesWithoutAddress(domainXML string) []missingMemoryDeviceAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model   string `xml:"model,attr"`
				Address struct {
					Type string `xml:"type,attr"`
				} `xml:"address"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceAddress
	for _, device := range domain.Devices.Memory {
		if strings.TrimSpace(device.Address.Type) != "" {
			continue
		}
		out = append(out, missingMemoryDeviceAddress{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
