package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// videosWithoutResolution reports that a readable definition has at least one
// video device with a resolution element whose x or y attribute is blank or
// not a positive integer. The adapter then has no usable display size. A
// video without a resolution element is not marked. The video model is not
// consulted here. A guest with no video device is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as
// an invalid resolution. The result never changes the adapter.
func videosWithoutResolution(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Resolution *struct {
						X string `xml:"x,attr"`
						Y string `xml:"y,attr"`
					} `xml:"resolution"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, video := range parsed.Devices.Videos {
		resolution := video.Model.Resolution
		if resolution == nil {
			continue
		}
		if !positiveResolution(resolution.X) || !positiveResolution(resolution.Y) {
			return true
		}
	}
	return false
}

func positiveResolution(value string) bool {
	number, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
	return err == nil && number > 0
}
