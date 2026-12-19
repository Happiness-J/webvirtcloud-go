package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidACPITableType reports that a readable os acpi table wrote a type
// attribute, but the value is empty or is not raw, rawset, slic, or msdm. An
// omitted acpi element, an omitted table element, or a missing type attribute,
// is not marked. The loader stateless switch is separate and does not fill
// this one. The notice never shows the type and never changes the ACPI table.
func invalidACPITableType(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return false
		}
		switch node := token.(type) {
		case xml.StartElement:
			stack = append(stack, node.Name.Local)
			if acpiTableTypeElement(stack) {
				value, ok := attrValue(node.Attr, "type")
				if ok && !acpiTableTypeValue(value) {
					return true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
	return false
}

func acpiTableTypeElement(stack []string) bool {
	return len(stack) >= 4 && stack[len(stack)-4] == "domain" && stack[len(stack)-3] == "os" && stack[len(stack)-2] == "acpi" && stack[len(stack)-1] == "table"
}

func acpiTableTypeValue(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "raw", "rawset", "slic", "msdm":
		return true
	default:
		return false
	}
}
