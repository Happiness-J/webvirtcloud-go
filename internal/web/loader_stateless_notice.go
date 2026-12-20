package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidLoaderStateless reports that a readable os loader wrote a stateless
// attribute, but the value is empty or is not yes or no. An omitted loader
// element, or a missing stateless attribute, is not marked. The loader secure
// switch is separate and does not fill this one. The notice never shows the
// switch and never changes the loader.
func invalidLoaderStateless(domainXML string) bool {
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
			if loaderStatelessElement(stack) {
				value, ok := attrValue(node.Attr, "stateless")
				if ok && !loaderStatelessValue(value) {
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

func loaderStatelessElement(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-3] == "domain" && stack[len(stack)-2] == "os" && stack[len(stack)-1] == "loader"
}

func loaderStatelessValue(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "yes", "no":
		return true
	default:
		return false
	}
}
