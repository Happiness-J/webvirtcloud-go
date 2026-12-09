package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// videosWithoutVGAMem reports that a readable definition has at least one
// video device whose model vgamem attribute is present but blank or not a
// positive integer. The adapter then has no usable count of 64 KiB video
// memory blocks. Omitting vgamem is not marked; that is the separate
// blank-vgamem notice. The video model is not consulted here. A guest with
// no video device is not marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an invalid block count. The
// result never changes the adapter.
func videosWithoutVGAMem(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					VGAMem *string `xml:"vgamem,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, video := range parsed.Devices.Videos {
		if video.Model.VGAMem != nil && !positiveVGAMem(*video.Model.VGAMem) {
			return true
		}
	}
	return false
}

func positiveVGAMem(value string) bool {
	number, err := strconv.ParseUint(strings.TrimSpace(value), 10, 32)
	return err == nil && number > 0
}
