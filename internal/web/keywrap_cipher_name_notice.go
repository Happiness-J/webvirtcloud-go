package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidKeywrapCipherName reports that a readable keywrap element wrote a
// cipher name, but the value is empty or not aes or dea. An omitted cipher
// element, or an omitted name attribute, is not marked. The suspend-to-disk
// notice is separate and does not fill this one. The notice never shows the
// algorithm and never changes key wrapping.
func invalidKeywrapCipherName(domainXML string) bool {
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
				value, ok := attrValue(node.Attr, "name")
				if !ok {
					continue
				}
				if !keywrapCipherName(value) {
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

func keywrapCipherElement(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "cipher" && stack[len(stack)-2] == "keywrap" && stack[len(stack)-3] == "domain"
}

func keywrapCipherName(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "aes", "dea":
		return true
	default:
		return false
	}
}
