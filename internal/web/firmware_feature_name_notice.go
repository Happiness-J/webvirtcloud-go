package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidFirmwareFeatureName reports that a readable os firmware feature wrote
// a name, but the value is empty or is not enrolled-keys or secure-boot. An
// omitted feature element, or a missing name attribute, is not marked. The
// firmware feature switch notice is separate and does not fill this one. The
// notice never shows the name and never changes firmware.
func invalidFirmwareFeatureName(domainXML string) bool {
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
			if firmwareFeatureElement(stack) {
				value, ok := attrValue(node.Attr, "name")
				if ok && !firmwareFeatureNameValue(value) {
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

func firmwareFeatureNameValue(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "enrolled-keys", "secure-boot":
		return true
	default:
		return false
	}
}
