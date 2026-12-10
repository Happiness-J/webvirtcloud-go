package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutFileTransfer reports that a readable definition has at least
// one graphics console whose filetransfer element is present and whose enable
// attribute is blank or not yes or no. The console then has no usable file
// transfer switch. A graphics console without a filetransfer element is not
// marked. Graphics mouse mode is not consulted here. A guest with no graphics
// console is not marked. A definition that cannot be parsed is not marked, so
// a lookup failure is not shown as an invalid file transfer switch. The result
// never changes the console.
func graphicsWithoutFileTransfer(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				FileTransfer *struct {
					Enable *string `xml:"enable,attr"`
				} `xml:"filetransfer"`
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
		if graphics.FileTransfer == nil {
			continue
		}
		value := ""
		if graphics.FileTransfer.Enable != nil {
			value = *graphics.FileTransfer.Enable
		}
		if !known[strings.ToLower(strings.TrimSpace(value))] {
			return true
		}
	}
	return false
}
