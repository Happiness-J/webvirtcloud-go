package web

import (
	"encoding/xml"
	"io"
	"regexp"
	"strings"
)

// redirdevLoadparmPattern matches a libvirt boot loadparm: one to eight
// letters, digits, dots, or spaces.
var redirdevLoadparmPattern = regexp.MustCompile(`^[a-zA-Z0-9. ]{1,8}$`)

// missingRedirdevBootLoadparm is a USB redirection device that has a boot
// loadparm but leaves it empty or outside the allowed pattern. An omitted
// loadparm attribute is not marked. The boot order is separate and does not
// fill this one. The notice only names the device, never shows the parameter,
// and never changes it.
type missingRedirdevBootLoadparm struct {
	Label string
}

// redirdevsWithInvalidBootLoadparm lists USB redirection devices whose boot
// loadparm is present but empty or not one to eight letters, digits, dots, or
// spaces. A device that omits loadparm is not marked. A known boot order,
// alias, type, or bus does not count as the loadparm. A definition that
// cannot be parsed, and a guest with no such device, are not marked. The
// result never shows the parameter and never changes the device.
func redirdevsWithInvalidBootLoadparm(domainXML string) []missingRedirdevBootLoadparm {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingRedirdevBootLoadparm
	var stack []string
	var kind, bus string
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
			case node.Name.Local == "redirdev" && parentName(stack) == "devices":
				kind, _ = attrValue(node.Attr, "type")
				bus, _ = attrValue(node.Attr, "bus")
			case node.Name.Local == "boot" && parentName(stack) == "redirdev":
				value, ok := attrValue(node.Attr, "loadparm")
				if ok && !validRedirdevLoadparm(value) {
					out = append(out, missingRedirdevBootLoadparm{Label: redirdevLabel(kind, bus)})
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "redirdev" && parentName(stack) == "devices" {
				kind, bus = "", ""
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func validRedirdevLoadparm(value string) bool {
	return value != "" && value == strings.TrimSpace(value) && redirdevLoadparmPattern.MatchString(value)
}
