package libvirt

import (
	"encoding/xml"
	"strings"
)

type GraphicsDisplay struct {
	Type     string
	Address  string
	Port     int
	Password bool
}

func ParseGraphics(xmlText string) []GraphicsDisplay {
	var doc struct {
		Devices struct {
			Graphics []struct {
				Type      string `xml:"type,attr"`
				Port      int    `xml:"port,attr"`
				TLSPort   int    `xml:"tlsPort,attr"`
				Listen    string `xml:"listen,attr"`
				Passwd    string `xml:"passwd,attr"`
				Listeners []struct {
					Address string `xml:"address,attr"`
				} `xml:"listen"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &doc); err != nil {
		return nil
	}
	out := make([]GraphicsDisplay, 0, len(doc.Devices.Graphics))
	for _, item := range doc.Devices.Graphics {
		if item.Type != "vnc" && item.Type != "spice" {
			continue
		}
		address := item.Listen
		for _, listener := range item.Listeners {
			if listener.Address != "" {
				address = listener.Address
				break
			}
		}
		// A negative or zero port means libvirt has no plain TCP listener.
		// The TLS port is a different channel and is not a substitute.
		port := item.Port
		if port < 1 || port > 65535 {
			port = 0
		}
		out = append(out, GraphicsDisplay{
			Type: item.Type, Address: address, Port: port,
			Password: strings.TrimSpace(item.Passwd) != "",
		})
	}
	return out
}

// ParseGraphicsPresence reports whether each VNC or SPICE display has a
// non-empty password without returning that password. libvirt omits passwd
// unless the caller asked for security-sensitive XML, so a redacted
// definition cannot answer this. A definition that cannot be parsed reports
// nothing, so a lookup failure is not shown as a missing password.
func ParseGraphicsPresence(xmlText string) []GraphicsDisplay {
	return ParseGraphics(xmlText)
}
