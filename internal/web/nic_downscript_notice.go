package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingNICDownscript reports interfaces whose downscript element is present
// but whose path is empty. An omitted interface, or an omitted downscript
// element, is not marked. A filled backend domain is separate and does not
// fill this one. An ethernet startup script is separate and does not fill
// this one. This notice lists a label and never shows the path or changes
// the NIC.
type missingNICDownscript struct {
	Label string
}

func nicsWithoutDownscript(domainXML string) []missingNICDownscript {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	var out []missingNICDownscript
	var iface missingNICDownscript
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
				iface = missingNICDownscript{}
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
			case node.Name.Local == "downscript" && parentName(stack) == "interface" && domainInterfaceElement(stack[:len(stack)-1]):
				path, _ := attrValue(node.Attr, "path")
				if strings.TrimSpace(path) == "" {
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
				iface = missingNICDownscript{}
				inInterface = false
				invalid = false
				sawMAC = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}
