package web

import (
	"encoding/xml"
	"strings"
)

// memoryBalloon is the configured balloon device. The notice only compares
// the model and never adds a device or changes the memory size.
type memoryBalloon struct {
	Model string
}

// missingMemoryBalloon reports that a readable definition has no virtio
// balloon. The default model is virtio, so a device without a model counts
// as enabled. Model "none" and any non-virtio model are missing. A definition
// that cannot be parsed is not marked.
func missingMemoryBalloon(xmlText string) *memoryBalloon {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Devices struct {
			Balloon *struct {
				Model string `xml:"model,attr"`
			} `xml:"memballoon"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	if parsed.Devices.Balloon == nil {
		return &memoryBalloon{Model: "none"}
	}
	model := strings.ToLower(strings.TrimSpace(parsed.Devices.Balloon.Model))
	if model == "" || model == "virtio" {
		return nil
	}
	return &memoryBalloon{Model: model}
}
