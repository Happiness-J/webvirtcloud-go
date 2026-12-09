package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutSharePolicy reports that a readable definition has at least
// one graphics console whose sharePolicy attribute is present but not
// allow-exclusive, force-shared, or ignore. The console then does not say
// whether clients may connect together. A console without the attribute is
// not marked. The listen type notice is separate and is not consulted here.
// A guest with no graphics console is not marked. A definition that cannot
// be parsed is not marked, so a lookup failure is not shown as a missing
// share policy. The result never changes the console.
func graphicsWithoutSharePolicy(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				SharePolicy *string `xml:"sharePolicy,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{"allow-exclusive": true, "force-shared": true, "ignore": true}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.SharePolicy == nil {
			continue
		}
		if !known[strings.ToLower(strings.TrimSpace(*graphics.SharePolicy))] {
			return true
		}
	}
	return false
}
