package web

import (
	"encoding/xml"
	"strings"
	"unicode"
)

// missingMemoryDeviceTargetAddress is a memory device whose target address
// base is present but empty or not optional 0x plus lowercase hexadecimal.
// Hot-plugged memory then has no usable target address. A target address
// that omits base is not marked. The memory device address notice is
// separate and is not consulted here. The notice only names the device,
// never shows the base, and never changes memory.
type missingMemoryDeviceTargetAddress struct {
	Model string
}

// memoryDevicesWithoutTargetAddress lists memory devices that fill target
// address base without optional 0x plus lowercase hexadecimal. A device
// that omits base, and a guest with no memory device, are not marked. A
// known address type does not count as the target address. A base on a
// nested child, or on another device, is not this value. A definition that
// cannot be parsed is not marked, so a lookup failure is not shown as an
// unusable target address. The result never changes memory and never
// returns the base.
func memoryDevicesWithoutTargetAddress(domainXML string) []missingMemoryDeviceTargetAddress {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Target *struct {
					Address *struct {
						Base *string `xml:"base,attr"`
					} `xml:"address"`
				} `xml:"target"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceTargetAddress
	for _, device := range domain.Devices.Memory {
		if device.Target == nil || device.Target.Address == nil || device.Target.Address.Base == nil || optionalLowerHexBase(device.Target.Address.Base) {
			continue
		}
		out = append(out, missingMemoryDeviceTargetAddress{Model: strings.TrimSpace(device.Model)})
	}
	return out
}

func optionalLowerHexBase(value *string) bool {
	if value == nil {
		return false
	}
	text := strings.TrimSpace(*value)
	if text == "" || text != *value {
		return false
	}
	if strings.HasPrefix(text, "0x") {
		text = text[2:]
	}
	if text == "" {
		return false
	}
	for _, r := range text {
		if !unicode.Is(unicode.ASCII_Hex_Digit, r) || unicode.IsUpper(r) {
			return false
		}
	}
	return true
}
