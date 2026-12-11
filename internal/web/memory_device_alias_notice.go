package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

var memoryDeviceAliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

// missingMemoryDeviceAlias is a memory device whose alias element is present
// but whose name is empty or not made of letters, digits, underscores,
// hyphens, or dots. Hot-plugged memory then has no usable alias. A device
// that omits alias is not marked. The memory device identifier notice is
// separate and is not consulted here. The notice only names the device,
// never shows the alias, and never changes memory.
type missingMemoryDeviceAlias struct {
	Model string
}

// memoryDevicesWithoutAlias lists memory devices that fill alias without a
// name made of letters, digits, underscores, hyphens, or dots. A device
// that omits alias, and a guest with no memory device, are not marked. A
// known identifier does not count as the alias. An alias on a nested child,
// or on another device, is not this value. A definition that cannot be
// parsed is not marked, so a lookup failure is not shown as an unusable
// alias. The result never changes memory and never returns the alias.
func memoryDevicesWithoutAlias(domainXML string) []missingMemoryDeviceAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model string `xml:"model,attr"`
				Alias *struct {
					Name *string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceAlias
	for _, device := range domain.Devices.Memory {
		if device.Alias == nil || memoryDeviceAliasName(device.Alias.Name) {
			continue
		}
		out = append(out, missingMemoryDeviceAlias{Model: strings.TrimSpace(device.Model)})
	}
	return out
}

func memoryDeviceAliasName(value *string) bool {
	if value == nil {
		return false
	}
	return memoryDeviceAliasPattern.MatchString(*value)
}
