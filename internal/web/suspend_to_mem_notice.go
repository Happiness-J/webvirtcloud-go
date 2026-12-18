package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidSuspendToMem reports that a readable pm element wrote
// suspend-to-mem enabled, but the value is empty or not yes or no. An omitted
// suspend-to-mem element, or an omitted enabled attribute, is not marked. The
// clock start notice is separate and does not fill this one. The notice never
// shows the switch and never changes power management.
func invalidSuspendToMem(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return false
		}
		if err != nil {
			return false
		}
		switch node := token.(type) {
		case xml.StartElement:
			stack = append(stack, node.Name.Local)
			if suspendToMemElement(stack) {
				value, ok := attrValue(node.Attr, "enabled")
				if !ok {
					continue
				}
				if !suspendToMemEnabled(value) {
					return true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func suspendToMemElement(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "suspend-to-mem" && stack[len(stack)-2] == "pm" && stack[len(stack)-3] == "domain"
}

func suspendToMemEnabled(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "yes", "no":
		return true
	default:
		return false
	}
}
