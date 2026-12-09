package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// videosWithoutVRAM reports that a readable definition has at least one video
// device whose model vram attribute is present but blank or not a positive
// integer. The adapter then has no usable video memory. Omitting vram is not
// marked; that is the separate blank-vram notice. The video model is not
// consulted here. A guest with no video device is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// invalid video memory. The result never changes the adapter.
func videosWithoutVRAM(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					VRAM *string `xml:"vram,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, video := range parsed.Devices.Videos {
		if video.Model.VRAM != nil && !positiveVRAM(*video.Model.VRAM) {
			return true
		}
	}
	return false
}

func positiveVRAM(value string) bool {
	number, err := strconv.ParseUint(strings.TrimSpace(value), 10, 32)
	return err == nil && number > 0
}
