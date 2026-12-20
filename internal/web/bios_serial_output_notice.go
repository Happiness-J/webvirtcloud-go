package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidBIOSSerialOutput reports that a readable os bios wrote useserial, but
// the value is empty or is not yes or no. An omitted bios element, or a missing
// useserial attribute, is not marked. The SMBIOS mode notice is separate and
// does not fill this one. The notice never shows the switch and never changes
// BIOS.
func invalidBIOSSerialOutput(domainXML string) bool {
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
			if biosSerialOutputElement(stack) {
				value, ok := attrValue(node.Attr, "useserial")
				if ok && !biosSerialOutputValue(value) {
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

func biosSerialOutputElement(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-3] == "domain" && stack[len(stack)-2] == "os" && stack[len(stack)-1] == "bios"
}

func biosSerialOutputValue(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "yes", "no":
		return true
	default:
		return false
	}
}
