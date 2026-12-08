package web

import (
	"encoding/xml"
	"strings"
)

// videosWithoutBus reports that a readable definition has at least one
// video device whose model bus is not virtio, pci, or usb. The display then
// attaches on the default bus. The video model is a separate notice and is
// not consulted here. A guest with no video device is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing bus. The result never changes the display.
func videosWithoutBus(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Bus string `xml:"bus,attr"`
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
	known := map[string]bool{"virtio": true, "pci": true, "usb": true}
	for _, video := range parsed.Devices.Videos {
		if !known[strings.ToLower(strings.TrimSpace(video.Model.Bus))] {
			return true
		}
	}
	return false
}
