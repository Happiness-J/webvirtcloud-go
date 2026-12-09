package web

import (
	"encoding/xml"
	"strings"
)

// videosWithoutAccel3D reports that a readable definition has at least one
// video device whose model accel3d attribute is present but not yes or no.
// The adapter then does not say whether 3D acceleration is on. Omitting
// accel3d is not marked; that is the separate blank-3D notice. The video
// model is not consulted here. A guest with no video device is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an invalid acceleration value. The result never changes the adapter.
func videosWithoutAccel3D(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					Accel3D *string `xml:"accel3d,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"yes": true, "no": true}
	for _, video := range parsed.Devices.Videos {
		if video.Model.Accel3D != nil && !known[strings.ToLower(strings.TrimSpace(*video.Model.Accel3D))] {
			return true
		}
	}
	return false
}
