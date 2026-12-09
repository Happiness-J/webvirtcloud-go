package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// videosWithoutHeadCount reports that a readable definition has at least one
// video device whose model heads attribute is present but blank or not a
// positive integer. The adapter then has no usable display count. Omitting
// heads is not marked; that is the separate blank-heads notice. The video
// model is not consulted here. A guest with no video device is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an invalid display count. The result never changes the adapter.
func videosWithoutHeadCount(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Heads *string `xml:"heads,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, video := range parsed.Devices.Videos {
		if video.Model.Heads != nil && !positiveHeadCount(*video.Model.Heads) {
			return true
		}
	}
	return false
}

func positiveHeadCount(value string) bool {
	number, err := strconv.ParseUint(strings.TrimSpace(value), 10, 32)
	return err == nil && number > 0
}
