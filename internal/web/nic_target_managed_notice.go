package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidNICTargetManaged reports interfaces whose target element fills
// managed with a value other than yes or no. An omitted interface, an omitted
// target element, or an omitted managed attribute is not marked. A filled
// target device name is separate and does not fill this one. This notice lists
// a label and never shows the switch or changes the NIC.
type invalidNICTargetManaged struct {
	Label string
}

func nicsWithInvalidTargetManaged(domainXML string) []invalidNICTargetManaged {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	var out []invalidNICTargetManaged
	var iface invalidNICTargetManaged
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
				iface = invalidNICTargetManaged{}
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
			case node.Name.Local == "target" && parentName(stack) == "interface" && domainInterfaceElement(stack[:len(stack)-1]):
				if value, ok := attrValue(node.Attr, "managed"); ok && !yesOrNo(value) {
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
				iface = invalidNICTargetManaged{}
				inInterface = false
				invalid = false
				sawMAC = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

// yesOrNo reports whether value is yes or no after surrounding space is
// ignored. An empty or unknown value is not a switch.
func yesOrNo(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "yes", "no":
		return true
	default:
		return false
	}
}
