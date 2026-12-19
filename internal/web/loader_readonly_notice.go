package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidLoaderReadonly reports that a readable os loader wrote a readonly
// attribute, but the value is empty or is not yes or no. An omitted loader
// element, or a missing readonly attribute, is not marked. The firmware
// feature name notice is separate and does not fill this one. The notice
// never shows the switch and never changes the loader.
func invalidLoaderReadonly(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return false
		}
		switch node := token.(type) {
		case xml.StartElement:
			stack = append(stack, node.Name.Local)
			if loaderReadonlyElement(stack) {
				value, ok := attrValue(node.Attr, "readonly")
				if ok && !loaderReadonlyValue(value) {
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
	return false
}

func loaderReadonlyElement(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-3] == "domain" && stack[len(stack)-2] == "os" && stack[len(stack)-1] == "loader"
}

func loaderReadonlyValue(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "yes", "no":
		return true
	default:
		return false
	}
}
