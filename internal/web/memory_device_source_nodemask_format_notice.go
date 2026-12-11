package web

import (
	"encoding/xml"
	"strings"
	"unicode"
)

// missingMemoryDeviceSourceNodeFormat is a memory device whose source
// nodemask is present but blank or not a number, range, exclusion, or a
// comma-separated combination of those. Hot-plugged memory then has no
// usable source-node format. A device that omits nodemask is not marked.
// The source node notice is separate and is not consulted here. The notice
// only names the model and never shows the node set or changes memory.
type missingMemoryDeviceSourceNodeFormat struct {
	Model string
}

// memoryDevicesWithoutSourceNodeFormat lists memory devices that fill source
// nodemask without a usable node-set format. A device that omits nodemask,
// and a guest with no memory device, are not marked. A non-empty source
// node does not count as a usable format. A nodemask on a nested child, or
// on another device, is not this value. A definition that cannot be parsed
// is not marked, so a lookup failure is not shown as an unusable format.
// The result never changes memory and never returns the node set.
func memoryDevicesWithoutSourceNodeFormat(domainXML string) []missingMemoryDeviceSourceNodeFormat {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Source *struct {
					NodeMask *string `xml:"nodemask"`
				} `xml:"source"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceSourceNodeFormat
	for _, device := range domain.Devices.Memory {
		if device.Source == nil || device.Source.NodeMask == nil || knownMemoryNodeSet(*device.Source.NodeMask) {
			continue
		}
		out = append(out, missingMemoryDeviceSourceNodeFormat{Model: strings.TrimSpace(device.Model)})
	}
	return out
}

// knownMemoryNodeSet reports whether value is a number, a range, an
// exclusion, or a comma-separated combination of those. Spaces around the
// whole value and around each comma are ignored. An empty value is not a
// node set.
func knownMemoryNodeSet(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	for _, part := range strings.Split(value, ",") {
		if !knownMemoryNodeSetPart(strings.TrimSpace(part)) {
			return false
		}
	}
	return true
}

func knownMemoryNodeSetPart(part string) bool {
	if part == "" {
		return false
	}
	body := part
	if strings.HasPrefix(body, "^") {
		body = body[1:]
		if body == "" {
			return false
		}
	}
	if strings.Contains(body, "-") {
		bounds := strings.Split(body, "-")
		if len(bounds) != 2 {
			return false
		}
		return decimalNodeNumber(bounds[0]) && decimalNodeNumber(bounds[1])
	}
	return decimalNodeNumber(body)
}

func decimalNodeNumber(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}
