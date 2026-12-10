package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// graphicsWithoutAudioID reports that a readable definition has at least
// one graphics console whose audio element carries an id attribute that is
// blank, not an integer, or outside 0 to 255. The console then has no
// usable audio device number. A graphics console without an audio element
// is not marked. An audio element without an id attribute is not marked.
// Graphics playback compression is not consulted here. A guest with no
// graphics console is not marked. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an invalid audio number.
// The result never changes the console.
func graphicsWithoutAudioID(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Audio *struct {
					ID *string `xml:"id,attr"`
				} `xml:"audio"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Audio == nil || graphics.Audio.ID == nil {
			continue
		}
		value := *graphics.Audio.ID
		number, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil || number < 0 || number > 255 || strconv.Itoa(number) != value {
			return true
		}
	}
	return false
}
