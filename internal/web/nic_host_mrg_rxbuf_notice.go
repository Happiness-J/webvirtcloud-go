package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidNICHostMergedRx reports interfaces whose driver host element names
// mrg_rxbuf, but the value is empty or not on or off. An omitted interface, an
// omitted driver, an omitted host element, or an omitted mrg_rxbuf attribute is
// not marked. Host UDP fragmentation offload is separate and does not fill this
// one. The notice lists a label and never shows the switch or changes the NIC.
type invalidNICHostMergedRx struct {
	Label string
}

func nicsWithInvalidHostMergedRx(domainXML string) []invalidNICHostMergedRx {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	var out []invalidNICHostMergedRx
	var iface invalidNICHostMergedRx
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
				iface = invalidNICHostMergedRx{}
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
			case node.Name.Local == "host" && nicDriverHostElement(stack):
				value, ok := attrValue(node.Attr, "mrg_rxbuf")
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
				iface = invalidNICHostMergedRx{}
				inInterface = false
				invalid = false
				sawMAC = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}
