package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// videosWithoutVRAM64 reports that a readable definition has at least one
// video device whose model vram64 attribute is present but blank or not a
// positive integer. The adapter then has no usable 64-bit video-memory
// window. Omitting vram64 is not marked; that is the separate blank-vram64
// notice. The video model is not consulted here. A guest with no video device
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid window. The result never changes
// the adapter.
func videosWithoutVRAM64(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					VRAM64 *string `xml:"vram64,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, video := range parsed.Devices.Videos {
		if video.Model.VRAM64 != nil && !positiveVRAM64(*video.Model.VRAM64) {
			return true
		}
	}
	return false
}

func positiveVRAM64(value string) bool {
	number, err := strconv.ParseUint(strings.TrimSpace(value), 10, 32)
	return err == nil && number > 0
}
