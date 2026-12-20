package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidNICGuestTSO6 reports interfaces whose driver guest element names
// tso6, but the value is empty or not on or off. An omitted interface, an
// omitted driver, an omitted guest element, or an omitted tso6 attribute is
// not marked. Guest IPv4 segmentation is separate and does not fill this
// one. The notice lists a label and never shows the switch or changes the NIC.
type invalidNICGuestTSO6 struct {
	Label string
}

func nicsWithInvalidGuestTSO6(domainXML string) []invalidNICGuestTSO6 {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	var out []invalidNICGuestTSO6
	var iface invalidNICGuestTSO6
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
				iface = invalidNICGuestTSO6{}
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
			case node.Name.Local == "guest" && nicDriverGuestElement(stack):
				value, ok := attrValue(node.Attr, "tso6")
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
				iface = invalidNICGuestTSO6{}
				inInterface = false
				invalid = false
				sawMAC = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}
