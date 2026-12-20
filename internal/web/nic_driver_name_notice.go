package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidNICDriverName reports interfaces whose driver element names a
// driver, but the value is empty or not qemu or vhost. An omitted interface,
// an omitted driver, or an omitted name attribute is not marked. A filled
// page_per_vq is separate and does not fill this one. This notice lists a
// label and never shows the name or changes the NIC.
type invalidNICDriverName struct {
	Label string
}

func nicsWithInvalidDriverName(domainXML string) []invalidNICDriverName {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	var out []invalidNICDriverName
	var iface invalidNICDriverName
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
				iface = invalidNICDriverName{}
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
				value, ok := attrValue(node.Attr, "name")
				if ok && !nicDriverNameText(value) {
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
				iface = invalidNICDriverName{}
				inInterface = false
				invalid = false
				sawMAC = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

// nicDriverNameText reports whether value is qemu or vhost after trimming
// surrounding spaces. Case does not matter. An empty value is not a name.
func nicDriverNameText(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "qemu", "vhost":
		return true
	default:
		return false
	}
}
