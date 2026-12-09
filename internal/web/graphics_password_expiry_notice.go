package web

import (
	"encoding/xml"
	"strings"
)

// graphicsWithoutPasswordExpiry reports that a readable definition has at
// least one graphics console with a password but without passwdValidTo. The
// console then has no password expiry. Neither the password nor the expiry
// value is returned. A console without a password is not marked. The password
// notice is separate and is not consulted here. A guest with no graphics
// console is not marked. A definition that cannot be parsed is not marked,
// so a lookup failure is not shown as a missing expiry. The result never
// changes the console.
func graphicsWithoutPasswordExpiry(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				Password *string `xml:"passwd,attr"`
				ValidTo  *string `xml:"passwdValidTo,attr"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.Password == nil || strings.TrimSpace(*graphics.Password) == "" {
			continue
		}
		if graphics.ValidTo == nil || strings.TrimSpace(*graphics.ValidTo) == "" {
			return true
		}
	}
	return false
}
