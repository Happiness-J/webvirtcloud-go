package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevROMBar is a host device whose ROM bar attribute is present
// but empty or not on or off. The device then has no usable ROM base
// switch. An omitted bar attribute is not marked. The ROM enabled switch is
// separate and does not fill this one. The notice only names the device and
// never changes it.
type missingHostdevROMBar struct {
	Type string
}

// hostdevsWithInvalidROMBar lists host devices that fill rom bar without on
// or off. A device that omits bar is not marked. A known enabled switch,
// type, or mode does not count as the ROM base switch. A bar attribute on
// another device, or on a nested child, is not this value. A definition
// that cannot be parsed, and a guest with no host device, are not marked.
// The result never changes the device.
func hostdevsWithInvalidROMBar(domainXML string) []missingHostdevROMBar {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevROMBar
	var stack []string
	var kind string
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return out
		}
		if err != nil {
			return nil
		}
		switch node := token.(type) {
		case xml.StartElement:
			stack = append(stack, node.Name.Local)
			switch {
			case node.Name.Local == "hostdev" && parentName(stack) == "devices":
				kind, _ = attrValue(node.Attr, "type")
			case node.Name.Local == "rom" && parentName(stack) == "hostdev":
				value, ok := attrValue(node.Attr, "bar")
				if ok && !onOffText(value) {
					out = append(out, missingHostdevROMBar{Type: strings.TrimSpace(kind)})
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "hostdev" && parentName(stack) == "devices" {
				kind = ""
			}
			stack = stack[:len(stack)-1]
		}
	}
}

// onOffText reports whether value is on or off after trimming surrounding
// spaces. Case does not matter. An empty value is not a switch.
func onOffText(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "on", "off":
		return true
	default:
		return false
	}
}
