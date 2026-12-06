package web

import (
	"encoding/xml"
	"strings"
)

// videosWithoutModel reports that a readable definition has at least one
// video device whose model type is not one of the known types. The display
// then uses the default model. VRAM and head count are separate notices and
// are not consulted here. A guest with no video device is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing model. The result never changes the display.
func videosWithoutModel(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Type string `xml:"type,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.Videos) == 0 {
		return false
	}
	known := map[string]bool{
		"vga": true, "cirrus": true, "vmvga": true, "xen": true, "vbox": true,
		"virtio": true, "gop": true, "none": true, "bochs": true, "ramfb": true,
		"qxl": true,
	}
	for _, video := range parsed.Devices.Videos {
		if !known[strings.ToLower(strings.TrimSpace(video.Model.Type))] {
			return true
		}
	}
	return false
}
