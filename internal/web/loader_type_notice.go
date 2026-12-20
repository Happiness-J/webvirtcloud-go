package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidLoaderType reports that a readable os loader wrote a type
// attribute, but the value is empty or is not rom or pflash. An omitted
// loader element, or a missing type attribute, is not marked. The loader
// readonly notice is separate and does not fill this one. The notice never
// shows the type and never changes the loader.
func invalidLoaderType(domainXML string) bool {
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
			if loaderTypeElement(stack) {
				value, ok := attrValue(node.Attr, "type")
				if ok && !loaderTypeValue(value) {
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

func loaderTypeElement(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-3] == "domain" && stack[len(stack)-2] == "os" && stack[len(stack)-1] == "loader"
}

func loaderTypeValue(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "rom", "pflash":
		return true
	default:
		return false
	}
}
