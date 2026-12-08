package web

import (
	"encoding/xml"
	"strings"
)

// memoryDevicesWithoutModel reports that a readable definition has at least
// one memory device whose model is not one of the known models. Hot-plugged
// memory then uses the default model. The memory backing source is a
// separate notice and is not consulted here. A guest with no memory device
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as a missing model. The result never changes
// the memory device.
func memoryDevicesWithoutModel(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Memory []struct {
				Model string `xml:"model,attr"`
			} `xml:"memory"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Memory) == 0 {
		return false
	}
	known := map[string]bool{
		"dimm":        true,
		"nvdimm":      true,
		"virtio-pmem": true,
		"virtio-mem":  true,
		"sgx-epc":     true,
	}
	for _, device := range parsed.Devices.Memory {
		if !known[strings.ToLower(strings.TrimSpace(device.Model))] {
			return true
		}
	}
	return false
}
