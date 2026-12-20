package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevReadOnly is a host device whose readonly element is present
// but not empty. The device then has no usable read-only marker. An omitted
// readonly element is not marked. The address type is separate and does not
// fill this one. The notice only names the device type and never changes the
// device.
type missingHostdevReadOnly struct {
	Type string
}

// hostdevsWithInvalidReadOnly lists host devices that fill readonly with
// child content. A device that omits readonly is not marked. A known address
// type, device type, or mode does not count as the read-only marker. A
// readonly element on another device, or on a nested child, is not this
// value. An empty element is usable. A definition that cannot be parsed, and
// a guest with no host device, are not marked. The result never changes the
// device and never returns the element content.
func hostdevsWithInvalidReadOnly(domainXML string) []missingHostdevReadOnly {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevReadOnly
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
			case node.Name.Local == "readonly" && parentName(stack) == "hostdev":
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
			if open && node.Name.Local == "readonly" && parentName(stack) == "hostdev" {
				if content {
					out = append(out, missingHostdevReadOnly{Type: strings.TrimSpace(kind)})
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
