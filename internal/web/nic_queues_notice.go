package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidNICQueues reports interfaces whose driver element names queues, but
// the value is empty or not a positive integer. An omitted interface, an
// omitted driver, or an omitted queues attribute is not marked. Hash report
// is separate and does not fill this one. This notice lists a label and never
// shows the count or changes the NIC.
type invalidNICQueues struct {
	Label string
}

func nicsWithInvalidQueues(domainXML string) []invalidNICQueues {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	var out []invalidNICQueues
	var iface invalidNICQueues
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
				iface = invalidNICQueues{}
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
				value, ok := attrValue(node.Attr, "queues")
				if ok && !positiveInteger(value) {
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
				iface = invalidNICQueues{}
				inInterface = false
				invalid = false
				sawMAC = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}
