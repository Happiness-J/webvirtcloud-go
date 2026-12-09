package web

import (
	"encoding/xml"
	"strings"
)

// videosWithoutEDID reports that a readable definition has at least one
// video device whose model edid attribute is present but not yes or no. The
// adapter then does not say whether the display identifier is on. Omitting
// edid is not marked; that is the separate blank-EDID notice. The video model
// is not consulted here. A guest with no video device is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an invalid identifier value. The result never changes the adapter.
func videosWithoutEDID(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					EDID *string `xml:"edid,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"yes": true, "no": true}
	for _, video := range parsed.Devices.Videos {
		if video.Model.EDID != nil && !known[strings.ToLower(strings.TrimSpace(*video.Model.EDID))] {
			return true
		}
	}
	return false
}
