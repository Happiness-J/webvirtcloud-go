package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidNVRAMTemplateFormat reports that a readable os nvram wrote a
// templateFormat attribute, but the value is empty or is not raw or qcow2.
// An omitted nvram element, or a missing templateFormat attribute, is not
// marked. The loader secure notice is separate and does not fill this one.
// The notice never shows the format and never changes firmware variables.
func invalidNVRAMTemplateFormat(domainXML string) bool {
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
			if nvramTemplateFormatElement(stack) {
				value, ok := attrValue(node.Attr, "templateFormat")
				if ok && !nvramTemplateFormatValue(value) {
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

func nvramTemplateFormatElement(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-3] == "domain" && stack[len(stack)-2] == "os" && stack[len(stack)-1] == "nvram"
}

func nvramTemplateFormatValue(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "raw", "qcow2":
		return true
	default:
		return false
	}
}
