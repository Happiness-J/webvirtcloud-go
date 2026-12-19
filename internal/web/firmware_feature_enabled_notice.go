package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidFirmwareFeatureEnabled reports that a readable os firmware feature
// wrote enabled, but the value is empty or is not yes or no. An omitted
// feature element, or a missing enabled attribute, is not marked. The launch
// security quote-generation path notice is separate and does not fill this
// one. The notice never shows the switch and never changes firmware.
func invalidFirmwareFeatureEnabled(domainXML string) bool {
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
				value, ok := attrValue(node.Attr, "enabled")
				if ok && !firmwareFeatureEnabledValue(value) {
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

func firmwareFeatureElement(stack []string) bool {
	return len(stack) == 4 && stack[0] == "domain" && stack[1] == "os" && stack[2] == "firmware" && stack[3] == "feature"
}

func firmwareFeatureEnabledValue(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "yes", "no":
		return true
	default:
		return false
	}
}
