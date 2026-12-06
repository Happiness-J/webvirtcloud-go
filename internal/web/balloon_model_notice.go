package web

import (
	"encoding/xml"
	"strings"
)

// balloonsWithoutModel reports that a readable definition has a memory
// balloon whose model is not one of the known models. The balloon then uses
// the default model. Whether a virtio balloon is enabled is a separate
// notice and is not consulted here. A guest with no balloon element is not
// marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing model. The result never changes the
// balloon.
func balloonsWithoutModel(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Balloon *struct {
				Model string `xml:"model,attr"`
			} `xml:"memballoon"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Devices.Balloon == nil {
		return false
	}
	known := map[string]bool{
		"virtio": true, "virtio-transitional": true,
		"virtio-non-transitional": true, "xen": true, "none": true,
	}
	return !known[strings.ToLower(strings.TrimSpace(parsed.Devices.Balloon.Model))]
}
