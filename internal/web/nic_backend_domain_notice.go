package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingNICBackendDomain reports interfaces whose backenddomain element is
// present but whose name is empty. An omitted interface, or an omitted
// backenddomain element, is not marked. A filled target-management switch is
// separate and does not fill this one. A backend domain on a data disk is
// separate and does not fill this one. This notice lists a label and never
// shows the domain name or changes the NIC.
type missingNICBackendDomain struct {
	Label string
}

func nicsWithoutBackendDomain(domainXML string) []missingNICBackendDomain {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	var out []missingNICBackendDomain
	var iface missingNICBackendDomain
	var inInterface bool
	var invalid bool
	var sawMAC bool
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
			case domainInterfaceElement(stack):
				iface = missingNICBackendDomain{}
				inInterface = true
				invalid = false
				sawMAC = false
				if value, ok := attrValue(node.Attr, "type"); ok {
					iface.Label = strings.TrimSpace(value)
				}
			case inInterface && node.Name.Local == "mac" && parentName(stack) == "interface":
				if value, ok := attrValue(node.Attr, "address"); ok && strings.TrimSpace(value) != "" {
					iface.Label = strings.TrimSpace(value)
					sawMAC = true
				}
			case inInterface && node.Name.Local == "model" && parentName(stack) == "interface":
				if value, ok := attrValue(node.Attr, "type"); ok && strings.TrimSpace(value) != "" && !sawMAC {
					iface.Label = strings.TrimSpace(value)
				}
			case node.Name.Local == "backenddomain" && parentName(stack) == "interface" && domainInterfaceElement(stack[:len(stack)-1]):
				name, _ := attrValue(node.Attr, "name")
				if strings.TrimSpace(name) == "" {
					invalid = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if domainInterfaceElement(stack) {
				if invalid {
					out = append(out, iface)
				}
				iface = missingNICBackendDomain{}
				inInterface = false
				invalid = false
				sawMAC = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}
