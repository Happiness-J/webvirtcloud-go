package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidNICPacked reports interfaces whose driver element names packed, but
// the value is empty or not on or off. An omitted interface, an omitted
// driver, or an omitted packed attribute is not marked. A filled ats is
// separate and does not fill this one. This notice lists a label and
// never shows the switch or changes the NIC.
type invalidNICPacked struct {
	Label string
}

func nicsWithInvalidPacked(domainXML string) []invalidNICPacked {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	var out []invalidNICPacked
	var iface invalidNICPacked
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
				iface = invalidNICPacked{}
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
			case node.Name.Local == "driver" && nicDriverElement(stack):
				value, ok := attrValue(node.Attr, "packed")
				if ok && !onOffText(value) {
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
				iface = invalidNICPacked{}
				inInterface = false
				invalid = false
				sawMAC = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}
