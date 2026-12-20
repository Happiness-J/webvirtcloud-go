package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingControllerACPINodeSet is a controller whose ACPI nodeset attribute is
// present but empty or not a CPU set. An omitted nodeset attribute is not
// marked. The ACPI index is separate and does not fill this one. The notice
// only names the controller, never shows the node set, and never changes the
// controller.
type missingControllerACPINodeSet struct {
	Type  string
	Index string
}

// controllersWithoutACPINodeSet lists controllers whose ACPI nodeset is
// present but empty or not a CPU set. A controller that omits nodeset is not
// marked. A known ACPI index, address detail, type, or controller index does
// not count as the node set. A nodeset attribute on another device, on a nested
// child, or on a controller outside devices, is not this value. A definition
// that cannot be parsed, and a guest with no such controller, are not marked.
// The result never shows the node set and never changes the controller.
func controllersWithoutACPINodeSet(domainXML string) []missingControllerACPINodeSet {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingControllerACPINodeSet
	var stack []string
	var controllerType, controllerIndex string
	var invalid bool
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
			case node.Name.Local == "controller" && parentName(stack) == "devices":
				controllerType, _ = attrValue(node.Attr, "type")
				controllerIndex, _ = attrValue(node.Attr, "index")
				invalid = false
			case node.Name.Local == "acpi" && parentName(stack) == "controller" && len(stack) >= 3 && stack[len(stack)-3] == "devices":
				value, ok := attrValue(node.Attr, "nodeset")
				if ok && !knownCPUSet(value) {
					invalid = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "controller" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingControllerACPINodeSet{
						Type:  strings.TrimSpace(controllerType),
						Index: strings.TrimSpace(controllerIndex),
					})
				}
				controllerType, controllerIndex = "", ""
				invalid = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}
