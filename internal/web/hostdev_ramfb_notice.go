package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevRAMFB is a PCI host device whose ramfb attribute is present
// but empty or not on or off. The device then has no usable compatible
// framebuffer. An omitted ramfb attribute is not marked. The boot ROM is
// separate and does not fill this one. The notice only names the device
// type and never changes the device.
type missingHostdevRAMFB struct {
	Type string
}

// hostdevsWithInvalidRAMFB lists PCI host devices that fill ramfb without
// on or off. A device that omits ramfb is not marked. A known boot ROM,
// type, or mode does not count as the framebuffer. A ramfb attribute on a
// non-PCI host device, on another device, or on a nested child, is not this
// value. A definition that cannot be parsed, and a guest with no PCI host
// device, are not marked. The result never changes the device.
func hostdevsWithInvalidRAMFB(domainXML string) []missingHostdevRAMFB {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevRAMFB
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
					value, ok := attrValue(node.Attr, "ramfb")
					if ok && !onOffText(value) {
						out = append(out, missingHostdevRAMFB{Type: strings.TrimSpace(kind)})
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
