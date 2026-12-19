package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidNVRAMFormat reports that a readable os nvram wrote a format
// attribute, but the value is empty or is not raw or qcow2. An omitted nvram
// element, or a missing format attribute, is not marked. The nvram template
// format notice is separate and does not fill this one. The notice never
// shows the format and never changes firmware variables.
func invalidNVRAMFormat(domainXML string) bool {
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
			if nvramFormatElement(stack) {
				value, ok := attrValue(node.Attr, "format")
				if ok && !nvramFormatValue(value) {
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

func nvramFormatElement(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-3] == "domain" && stack[len(stack)-2] == "os" && stack[len(stack)-1] == "nvram"
}

func nvramFormatValue(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "raw", "qcow2":
		return true
	default:
		return false
	}
}
