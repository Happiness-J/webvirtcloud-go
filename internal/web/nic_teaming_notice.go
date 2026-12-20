package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidNICTeaming reports interfaces whose teaming element is present but
// not a usable persistent or transient team. An omitted interface or an
// omitted teaming element is not marked. A filled driver name is separate and
// does not fill this one. This notice lists a label and never shows the
// alias or changes the NIC.
type invalidNICTeaming struct {
	Label string
}

func nicsWithInvalidTeaming(domainXML string) []invalidNICTeaming {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	var out []invalidNICTeaming
	var iface invalidNICTeaming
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
				iface = invalidNICTeaming{}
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
			case node.Name.Local == "teaming" && parentName(stack) == "interface" && domainInterfaceElement(stack[:len(stack)-1]):
				if !usableNICTeaming(node.Attr) {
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
				iface = invalidNICTeaming{}
				inInterface = false
				invalid = false
				sawMAC = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

// usableNICTeaming reports whether teaming is persistent without an alias, or
// transient with an alias. A persistent team that also names an alias is not
// usable. An empty or unknown type is not usable.
func usableNICTeaming(attrs []xml.Attr) bool {
	teamType, hasType := attrValue(attrs, "type")
	persistent, hasPersistent := attrValue(attrs, "persistent")
	switch strings.ToLower(strings.TrimSpace(teamType)) {
	case "persistent":
		return hasType && !hasPersistent
	case "transient":
		return hasType && nicTeamingAlias(persistent)
	default:
		return false
	}
}

// nicTeamingAlias reports whether value is an alias after trimming is
// rejected. Spaces inside or around the name are not an alias. An empty
// value is not an alias.
func nicTeamingAlias(value string) bool {
	if value == "" || strings.TrimSpace(value) != value {
		return false
	}
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-', r == '.':
		default:
			return false
		}
	}
	return true
}
