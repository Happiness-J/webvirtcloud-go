package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevACPIIndex is a host device whose ACPI index attribute is
// present but empty or not a non-negative integer. The device then has no
// usable ACPI index. An omitted index attribute is not marked. The startup
// policy is separate and does not fill this one. The notice only names the
// device and never changes it.
type missingHostdevACPIIndex struct {
	Type string
}

// hostdevsWithInvalidACPIIndex lists host devices that fill acpi index
// without a non-negative integer. A device that omits index is not marked. A
// known startup policy, ROM switch, type, or mode does not count as the ACPI
// index. An index attribute on another device, or on a nested child, is not
// this value. A definition that cannot be parsed, and a guest with no host
// device, are not marked. The result never changes the device.
func hostdevsWithInvalidACPIIndex(domainXML string) []missingHostdevACPIIndex {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevACPIIndex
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
			case node.Name.Local == "acpi" && parentName(stack) == "hostdev":
				value, ok := attrValue(node.Attr, "index")
				if ok && !nonNegativeIntegerText(value) {
					out = append(out, missingHostdevACPIIndex{Type: strings.TrimSpace(kind)})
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
