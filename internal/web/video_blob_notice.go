package web

import (
	"encoding/xml"
	"strings"
)

// videosWithoutBlob reports that a readable definition has at least one virtio
// video device whose model blob attribute is present but not on or off. The
// adapter then does not say whether the display buffer is on. Omitting blob
// is not marked; that is the separate blank-blob notice. A non-virtio adapter
// is not marked. A guest with no video device is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as an
// invalid buffer value. The result never changes the adapter.
func videosWithoutBlob(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Type string  `xml:"type,attr"`
					Blob *string `xml:"blob,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"on": true, "off": true}
	for _, video := range parsed.Devices.Videos {
		if !strings.EqualFold(strings.TrimSpace(video.Model.Type), "virtio") {
			continue
		}
		if video.Model.Blob != nil && !known[strings.ToLower(strings.TrimSpace(*video.Model.Blob))] {
			return true
		}
	}
	return false
}
