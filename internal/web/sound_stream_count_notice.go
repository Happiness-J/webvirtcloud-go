package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// soundsWithoutStreamCount reports that a readable definition has at least one
// sound device whose streams attribute is present but blank or not a positive
// integer. The card then has no usable stream count. Omitting streams is not
// marked; that is the separate missing-streams notice. Multichannel is not
// consulted here. A guest with no sound device is not marked. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as an
// invalid stream count. The result never changes the sound device.
func soundsWithoutStreamCount(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Sounds []struct {
				Streams *string `xml:"streams,attr"`
			} `xml:"sound"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, sound := range parsed.Devices.Sounds {
		if sound.Streams != nil && !positiveStreamCount(*sound.Streams) {
			return true
		}
	}
	return false
}

func positiveStreamCount(value string) bool {
	number, err := strconv.ParseUint(strings.TrimSpace(value), 10, 32)
	return err == nil && number > 0
}
