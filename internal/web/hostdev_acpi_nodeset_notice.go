package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevACPINodeSet is a host device whose ACPI nodeset attribute is
// present but empty or not a CPU set. The device then has no usable ACPI node
// set. An omitted nodeset attribute is not marked. The ACPI index and startup
// policy are separate and do not fill this one. The notice only names the
// device and never shows the node set or changes the device.
type missingHostdevACPINodeSet struct {
	Type string
}

// hostdevsWithInvalidACPINodeSet lists host devices that fill acpi nodeset
// without a CPU set. A device that omits nodeset is not marked. A known ACPI
// index, startup policy, ROM switch, type, or mode does not count as the node
// set. A nodeset on another device, or on a nested child, is not this value.
// A definition that cannot be parsed, and a guest with no host device, are
// not marked. The result never changes the device and never returns the node
// set.
func hostdevsWithInvalidACPINodeSet(domainXML string) []missingHostdevACPINodeSet {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevACPINodeSet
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
				value, ok := attrValue(node.Attr, "nodeset")
				if ok && !knownCPUSet(value) {
					out = append(out, missingHostdevACPINodeSet{Type: strings.TrimSpace(kind)})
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
