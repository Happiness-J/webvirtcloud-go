package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevNetInterface is a net host device whose source interface
// element is present but empty. The device then has no usable network
// interface. An omitted interface element is not marked, and a host device
// that is not net is not marked. A non-empty interface name is not marked.
// The notice only names the device type and never shows or changes the name.
type missingHostdevNetInterface struct {
	Type string
}

// hostdevsWithBlankNetInterface lists net devices that fill source
// interface without a name. A device that omits interface is not marked. A
// known device type does not count as this interface. An interface element
// on a host device that is not net, or outside its source, is not this
// value. A definition that cannot be parsed, and a guest with no net
// device, are not marked. The result never shows the interface name or
// changes the device.
func hostdevsWithBlankNetInterface(domainXML string) []missingHostdevNetInterface {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevNetInterface
	var stack []string
	var kind string
	var open bool
	var text string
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
			case node.Name.Local == "interface" && netInterfaceParent(stack) && netHostdevType(kind):
				open = true
				text = ""
			case open:
				text = " "
			}
		case xml.CharData:
			if open {
				text += string(node)
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if open && node.Name.Local == "interface" && netInterfaceParent(stack) {
				if strings.TrimSpace(text) == "" {
					out = append(out, missingHostdevNetInterface{Type: strings.TrimSpace(kind)})
				}
				open = false
				text = ""
			}
			if node.Name.Local == "hostdev" && parentName(stack) == "devices" {
				kind = ""
				open = false
				text = ""
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func netInterfaceParent(stack []string) bool {
	if len(stack) < 4 || stack[len(stack)-1] != "interface" {
		return false
	}
	return stack[len(stack)-2] == "source" && stack[len(stack)-3] == "hostdev" && stack[len(stack)-4] == "devices"
}

// netHostdevType reports whether value is the net device type after
// trimming surrounding spaces. Case does not matter. A guest interface or a
// network source is not this host device.
func netHostdevType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "net")
}
