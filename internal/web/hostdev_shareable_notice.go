package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevShareable is a host device whose shareable element is present
// but not empty. The device then has no usable share marker. An omitted
// shareable element is not marked. The read-only marker is separate and does
// not fill this one. The notice only names the device type and never changes
// the device.
type missingHostdevShareable struct {
	Type string
}

// hostdevsWithInvalidShareable lists host devices that fill shareable with
// child content. A device that omits shareable is not marked. A known
// read-only marker, device type, or mode does not count as the share marker.
// A shareable element on another device, or on a nested child, is not this
// value. An empty element is usable. A definition that cannot be parsed, and
// a guest with no host device, are not marked. The result never changes the
// device and never returns the element content.
func hostdevsWithInvalidShareable(domainXML string) []missingHostdevShareable {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevShareable
	var stack []string
	var kind string
	var open bool
	var content bool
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
			case node.Name.Local == "shareable" && parentName(stack) == "hostdev":
				open = true
				content = false
			case open:
				content = true
			}
		case xml.CharData:
			if open && strings.TrimSpace(string(node)) != "" {
				content = true
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if open && node.Name.Local == "shareable" && parentName(stack) == "hostdev" {
				if content {
					out = append(out, missingHostdevShareable{Type: strings.TrimSpace(kind)})
				}
				open = false
				content = false
			}
			if node.Name.Local == "hostdev" && parentName(stack) == "devices" {
				kind = ""
			}
			stack = stack[:len(stack)-1]
		}
	}
}
