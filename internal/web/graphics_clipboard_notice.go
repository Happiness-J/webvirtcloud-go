package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutClipboard reports that a readable definition has at least
// one graphics console whose clipboard element is present and whose
// copypaste attribute is blank or not yes or no. The console then has no
// usable clipboard switch. A graphics console without a clipboard element
// is not marked. Graphics streaming mode is not consulted here. A guest
// with no graphics console is not marked. A definition that cannot be
// parsed is not marked, so a lookup failure is not shown as an invalid
// clipboard switch. The result never changes the console.
func graphicsWithoutClipboard(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Clipboard *struct {
					CopyPaste *string `xml:"copypaste,attr"`
				} `xml:"clipboard"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{
		"yes": true,
		"no":  true,
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Clipboard == nil {
			continue
		}
		value := ""
		if graphics.Clipboard.CopyPaste != nil {
			value = *graphics.Clipboard.CopyPaste
		}
		if !known[strings.ToLower(strings.TrimSpace(value))] {
			return true
		}
	}
	return false
}
