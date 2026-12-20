package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevDisplay is a PCI host device whose display attribute is
// present but empty or not on or off. The device then has no usable display
// switch. An omitted display attribute is not marked. The compatible
// framebuffer is separate and does not fill this one. The notice only names
// the device type and never changes the device.
type missingHostdevDisplay struct {
	Type string
}

// hostdevsWithInvalidDisplay lists PCI host devices that fill display
// without on or off. A device that omits display is not marked. A known
// framebuffer, type, or mode does not count as the display switch. A display
// attribute on a non-PCI host device, on another device, or on a nested
// child, is not this value. A definition that cannot be parsed, and a guest
// with no PCI host device, are not marked. The result never changes the
// device.
func hostdevsWithInvalidDisplay(domainXML string) []missingHostdevDisplay {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevDisplay
	var stack []string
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
			if node.Name.Local == "hostdev" && parentName(stack) == "devices" {
				kind, _ := attrValue(node.Attr, "type")
				if pciHostdevType(kind) {
					value, ok := attrValue(node.Attr, "display")
					if ok && !onOffText(value) {
						out = append(out, missingHostdevDisplay{Type: strings.TrimSpace(kind)})
					}
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			stack = stack[:len(stack)-1]
		}
	}
}
