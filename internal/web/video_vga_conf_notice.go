package web

import (
	"encoding/xml"
	"strings"
)

// videosWithoutVGAConf reports that a readable definition has at least one
// video device whose model vgaconf attribute is present but blank or not io,
// on, or off. The adapter then has no usable text mode. Omitting vgaconf is
// not marked; that is the separate blank-text-mode notice. The video model is
// not consulted here. A guest with no video device is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as an
// invalid text mode. The result never changes the adapter.
func videosWithoutVGAConf(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					VGAConf *string `xml:"vgaconf,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"io": true, "on": true, "off": true}
	for _, video := range parsed.Devices.Videos {
		if video.Model.VGAConf != nil && !known[strings.ToLower(strings.TrimSpace(*video.Model.VGAConf))] {
			return true
		}
	}
	return false
}
