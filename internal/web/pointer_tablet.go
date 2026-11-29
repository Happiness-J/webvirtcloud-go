package web

import (
	"encoding/xml"
	"strings"
)

// pointerTablet is an absolute USB tablet. A relative PS/2 mouse is not a
// tablet. The notice only compares the configured device and never adds one.
type pointerTablet struct {
	Bus  string
	Type string
}

// missingPointerTablet reports that a readable definition has no USB tablet.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing device. The result never adds or removes an input
// device.
func missingPointerTablet(xmlText string) *pointerTablet {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Devices struct {
			Inputs []struct {
				Type string `xml:"type,attr"`
				Bus  string `xml:"bus,attr"`
			} `xml:"input"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	for _, item := range parsed.Devices.Inputs {
		kind := strings.ToLower(strings.TrimSpace(item.Type))
		bus := strings.ToLower(strings.TrimSpace(item.Bus))
		if kind == "tablet" && (bus == "" || bus == "usb") {
			return nil
		}
	}
	return &pointerTablet{Bus: "ps2", Type: "mouse"}
}
