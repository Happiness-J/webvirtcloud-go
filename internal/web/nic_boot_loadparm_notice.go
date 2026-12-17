package web

import (
	"encoding/xml"
	"io"
	"regexp"
	"strings"
)

// nicLoadparmPattern matches a libvirt boot loadparm: one to eight letters,
// digits, dots, or spaces.
var nicLoadparmPattern = regexp.MustCompile(`^[a-zA-Z0-9. ]{1,8}$`)

// missingNICBootLoadparm is an interface that has a boot loadparm but leaves
// it empty or outside the allowed pattern. An omitted loadparm attribute is
// not marked. The boot order is separate and does not fill this one. The
// notice only names the interface, never shows the parameter, and never
// changes the NIC.
type missingNICBootLoadparm struct {
	Label string
}

// nicsWithInvalidBootLoadparm lists interfaces whose boot loadparm is present
// but empty or not one to eight letters, digits, dots, or spaces. An
// interface that omits loadparm is not marked. A known boot order, MAC,
// model, or connection type does not count as the loadparm. A boot element
// on another device is not this value. A definition that cannot be parsed,
// and a guest with no interface, are not marked. The result never shows the
// parameter and never changes the NIC.
func nicsWithInvalidBootLoadparm(domainXML string) []missingNICBootLoadparm {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingNICBootLoadparm
	var stack []string
	var mac, model, kind string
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
			case node.Name.Local == "interface" && parentName(stack) == "devices":
				kind, _ = attrValue(node.Attr, "type")
				mac, model = "", ""
			case node.Name.Local == "mac" && parentName(stack) == "interface":
				mac, _ = attrValue(node.Attr, "address")
			case node.Name.Local == "model" && parentName(stack) == "interface":
				model, _ = attrValue(node.Attr, "type")
			case node.Name.Local == "boot" && parentName(stack) == "interface" && grandparentName(stack) == "devices":
				value, ok := attrValue(node.Attr, "loadparm")
				if ok && !validNICLoadparm(value) {
					out = append(out, missingNICBootLoadparm{Label: nicIdentity(mac, model, kind)})
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "interface" && parentName(stack) == "devices" {
				mac, model, kind = "", "", ""
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func nicIdentity(mac, model, kind string) string {
	label := strings.TrimSpace(mac)
	if label == "" {
		label = strings.TrimSpace(model)
	}
	if label == "" {
		label = strings.TrimSpace(kind)
	}
	return label
}

func validNICLoadparm(value string) bool {
	return value != "" && value == strings.TrimSpace(value) && nicLoadparmPattern.MatchString(value)
}
