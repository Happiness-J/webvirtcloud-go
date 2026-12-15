package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingRedirdevACPIIndex is a USB redirection device that fills an ACPI
// index without a non-negative integer. The redirected device then has no
// usable ACPI index. An omitted index attribute is not marked. The boot
// loadparm is separate and does not fill this one. The notice only names the
// device and never changes it.
type missingRedirdevACPIIndex struct {
	Label string
}

// redirdevsWithInvalidACPIIndex lists USB redirection devices whose ACPI
// index is present but empty or not a non-negative integer. A device that
// omits index is not marked. A known boot loadparm, alias, type, or bus does
// not count as the ACPI index. An index on another device, or on a nested
// child, is not this value. A definition that cannot be parsed, and a guest
// with no such device, are not marked. The result never changes the device.
func redirdevsWithInvalidACPIIndex(domainXML string) []missingRedirdevACPIIndex {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingRedirdevACPIIndex
	var stack []string
	var kind, bus string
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
			case node.Name.Local == "redirdev" && parentName(stack) == "devices":
				kind, _ = attrValue(node.Attr, "type")
				bus, _ = attrValue(node.Attr, "bus")
			case node.Name.Local == "acpi" && parentName(stack) == "redirdev":
				value, ok := attrValue(node.Attr, "index")
				if ok && !nonNegativeIntegerText(value) {
					out = append(out, missingRedirdevACPIIndex{Label: redirdevLabel(kind, bus)})
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "redirdev" && parentName(stack) == "devices" {
				kind, bus = "", ""
			}
			stack = stack[:len(stack)-1]
		}
	}
}
