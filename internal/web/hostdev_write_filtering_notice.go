package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevWriteFiltering is a PCI host device whose source
// writeFiltering attribute is present but empty or not yes or no. The
// device then has no usable write filtering. An omitted writeFiltering
// attribute is not marked. The guest reset is separate and does not fill
// this one. The notice only names the device type and never changes the
// device.
type missingHostdevWriteFiltering struct {
	Type string
}

// hostdevsWithInvalidWriteFiltering lists PCI host devices that fill source
// writeFiltering without yes or no. A device that omits writeFiltering is
// not marked. A known guest reset, type, or mode does not count as the
// write filtering. A writeFiltering attribute on a non-PCI host device, on
// another device, or on a nested child, is not this value. A definition
// that cannot be parsed, and a guest with no PCI host device, are not
// marked. The result never changes the device.
func hostdevsWithInvalidWriteFiltering(domainXML string) []missingHostdevWriteFiltering {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevWriteFiltering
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
			case node.Name.Local == "source" && parentName(stack) == "hostdev" && pciHostdevType(kind):
				value, ok := attrValue(node.Attr, "writeFiltering")
				if ok && !yesNoText(value) {
					out = append(out, missingHostdevWriteFiltering{Type: strings.TrimSpace(kind)})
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

// pciHostdevType reports whether value is the PCI host-device type after
// trimming surrounding spaces. Case does not matter.
func pciHostdevType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "pci")
}
