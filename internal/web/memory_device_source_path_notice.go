package web

import (
	"encoding/xml"
	"path"
	"strings"
)

// missingMemoryDeviceSourcePath is a memory device whose source path element
// is present but empty or not an absolute path. Persistent memory then has
// no usable source path. A device that omits path is not marked. The source
// node notice is separate and is not consulted here. The notice only names
// the device, never shows the path, and never changes memory.
type missingMemoryDeviceSourcePath struct {
	Model string
}

// memoryDevicesWithoutSourcePath lists memory devices that fill source path
// without an absolute path. A device that omits path, and a guest with no
// memory device, are not marked. A known source node does not count as the
// source path. A path on a nested child, or on another device, is not this
// value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unusable source path. The result never changes
// memory and never returns the path.
func memoryDevicesWithoutSourcePath(domainXML string) []missingMemoryDeviceSourcePath {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Memory []struct {
				Model  string `xml:"model,attr"`
				Source *struct {
					Path *string `xml:"path"`
				} `xml:"source"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingMemoryDeviceSourcePath
	for _, device := range domain.Devices.Memory {
		if device.Source == nil || device.Source.Path == nil || absoluteMemorySourcePath(device.Source.Path) {
			continue
		}
		out = append(out, missingMemoryDeviceSourcePath{Model: strings.TrimSpace(device.Model)})
	}
	return out
}

func absoluteMemorySourcePath(value *string) bool {
	if value == nil {
		return false
	}
	text := *value
	trimmed := strings.TrimSpace(text)
	return trimmed != "" && trimmed == text && path.IsAbs(trimmed) && !strings.ContainsAny(trimmed, "\r\n")
}
