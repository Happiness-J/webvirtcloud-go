package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidKeywrapCipherState reports that a readable keywrap element wrote a
// cipher state, but the value is empty or not on or off. An omitted cipher
// element, or an omitted state attribute, is not marked. The cipher name
// notice is separate and does not fill this one. The notice never shows the
// state and never changes key wrapping.
func invalidKeywrapCipherState(domainXML string) bool {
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
			if keywrapCipherElement(stack) {
				value, ok := attrValue(node.Attr, "state")
				if !ok {
					continue
				}
				if !keywrapCipherState(value) {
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

func keywrapCipherState(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "on", "off":
		return true
	default:
		return false
	}
}
