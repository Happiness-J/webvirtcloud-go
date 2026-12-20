package web

import (
	"encoding/xml"
	"io"
	"regexp"
	"strings"
)

// hostdevLoadparmPattern matches a libvirt boot loadparm: one to eight
// letters, digits, dots, or spaces.
var hostdevLoadparmPattern = regexp.MustCompile(`^[a-zA-Z0-9. ]{1,8}$`)

// missingHostdevBootLoadparm is a host device that has a boot loadparm but
// leaves it empty or outside the allowed pattern. An omitted loadparm
// attribute is not marked. The boot order is separate and does not fill this
// one. The notice only names the device type, never shows the parameter, and
// never changes the device.
type missingHostdevBootLoadparm struct {
	Type string
}

// hostdevsWithInvalidBootLoadparm lists host devices whose boot loadparm is
// present but empty or not one to eight letters, digits, dots, or spaces. A
// host device that omits loadparm is not marked. A known boot order, startup
// policy, or device type does not count as the loadparm. A boot element on
// another device is not this value. A definition that cannot be parsed, and a
// guest with no host device, are not marked. The result never shows the
// parameter and never changes the device.
func hostdevsWithInvalidBootLoadparm(domainXML string) []missingHostdevBootLoadparm {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevBootLoadparm
	var stack []string
	var kind string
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
			case node.Name.Local == "boot" && parentName(stack) == "hostdev" && grandparentName(stack) == "devices":
				value, ok := attrValue(node.Attr, "loadparm")
				if ok && !validHostdevLoadparm(value) {
					out = append(out, missingHostdevBootLoadparm{Type: strings.TrimSpace(kind)})
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "hostdev" && parentName(stack) == "devices" {
				kind = ""
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func validHostdevLoadparm(value string) bool {
	return value != "" && value == strings.TrimSpace(value) && hostdevLoadparmPattern.MatchString(value)
}
