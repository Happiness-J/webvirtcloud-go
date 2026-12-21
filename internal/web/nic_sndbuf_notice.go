package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidNICSendBuffer reports interfaces whose tune element includes sndbuf,
// but the value is empty or not a non-negative integer. An omitted interface,
// an omitted tune element, or an omitted sndbuf element is not marked. A
// filled stop script is separate and does not fill this one. This notice
// lists a label and never shows the buffer size or changes the NIC.
type invalidNICSendBuffer struct {
	Label string
}

func nicsWithInvalidSendBuffer(domainXML string) []invalidNICSendBuffer {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	var out []invalidNICSendBuffer
	var iface invalidNICSendBuffer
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
				iface = invalidNICSendBuffer{}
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
			case node.Name.Local == "sndbuf" && parentName(stack) == "tune" && nicTuneElement(stack[:len(stack)-1]):
				var value string
				if err := decoder.DecodeElement(&value, &node); err != nil {
					return nil
				}
				if len(stack) == 0 || stack[len(stack)-1] != "sndbuf" {
					return nil
				}
				stack = stack[:len(stack)-1]
				if !nonNegativeIntegerText(value) {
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
				iface = invalidNICSendBuffer{}
				inInterface = false
				invalid = false
				sawMAC = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func nicTuneElement(stack []string) bool {
	return len(stack) >= 4 && stack[len(stack)-1] == "tune" && domainInterfaceElement(stack[:len(stack)-1])
}
