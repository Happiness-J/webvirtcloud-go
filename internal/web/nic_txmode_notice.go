package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidNICTXMode reports interfaces whose driver element names txmode, but
// the value is empty or neither iothread nor timer. An omitted interface, an
// omitted driver, or an omitted txmode attribute is not marked. A filled
// transmit queue size is separate and does not fill this one. A missing
// transmit mode is also separate. This notice lists a label and never shows
// the mode or changes the NIC.
type invalidNICTXMode struct {
	Label string
}

func nicsWithInvalidTXMode(domainXML string) []invalidNICTXMode {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	var out []invalidNICTXMode
	var iface invalidNICTXMode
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
				iface = invalidNICTXMode{}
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
				value, ok := attrValue(node.Attr, "txmode")
				if ok && !validTXMode(value) {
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
				iface = invalidNICTXMode{}
				inInterface = false
				invalid = false
				sawMAC = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func validTXMode(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "iothread", "timer":
		return true
	default:
		return false
	}
}
