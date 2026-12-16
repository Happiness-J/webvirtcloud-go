package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevTeaming is a PCI host device whose teaming element is present
// but not a usable persistent or transient team. The device then has no usable
// teaming. An omitted teaming element is not marked, and a non-PCI host
// device is not marked. The notice only names the device type, never shows
// the alias, and never changes the device.
type missingHostdevTeaming struct {
	Type string
}

// hostdevsWithInvalidTeaming lists PCI host devices that fill teaming without
// type persistent or transient, or fill transient without a persistent alias.
// A device that omits teaming is not marked. A known share marker, read-only
// marker, device type, or address does not count as the team. A teaming
// element on another device, or on a nested child, is not this value. A
// definition that cannot be parsed, and a guest with no PCI host device, are
// not marked. The result never changes the device and never returns the alias.
func hostdevsWithInvalidTeaming(domainXML string) []missingHostdevTeaming {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevTeaming
	var stack []string
	var kind string
	var open bool
	var teamType string
	var persistent string
	var hasPersistent bool
	var nested bool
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
			case node.Name.Local == "hostdev" && parentName(stack) == "devices":
				kind, _ = attrValue(node.Attr, "type")
			case node.Name.Local == "teaming" && parentName(stack) == "hostdev":
				open = true
				teamType, _ = attrValue(node.Attr, "type")
				persistent, hasPersistent = attrValue(node.Attr, "persistent")
				nested = false
			case open:
				nested = true
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if open && node.Name.Local == "teaming" && parentName(stack) == "hostdev" {
				if strings.EqualFold(strings.TrimSpace(kind), "pci") && !usableHostdevTeaming(teamType, persistent, hasPersistent, nested) {
					out = append(out, missingHostdevTeaming{Type: strings.TrimSpace(kind)})
				}
				open = false
			}
			if node.Name.Local == "hostdev" && parentName(stack) == "devices" {
				kind = ""
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func usableHostdevTeaming(teamType, persistent string, hasPersistent, nested bool) bool {
	if nested {
		return false
	}
	switch strings.TrimSpace(teamType) {
	case "persistent":
		return !hasPersistent
	case "transient":
		return hostdevAliasUsable(persistent)
	default:
		return false
	}
}

func hostdevAliasUsable(name string) bool {
	if strings.TrimSpace(name) != name || name == "" {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-', r == '.':
		default:
			return false
		}
	}
	return true
}
