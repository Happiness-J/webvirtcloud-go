package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidSMBIOSMode reports that a readable os smbios wrote a mode, but the
// value is empty or is not emulate, host, or sysinfo. An omitted smbios
// element, or a missing mode attribute, is not marked. The boot menu timeout
// notice is separate and does not fill this one. The notice never shows the
// mode and never changes SMBIOS.
func invalidSMBIOSMode(domainXML string) bool {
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
			if smbiosModeElement(stack) {
				value, ok := attrValue(node.Attr, "mode")
				if ok && !smbiosModeValue(value) {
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

func smbiosModeElement(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-3] == "domain" && stack[len(stack)-2] == "os" && stack[len(stack)-1] == "smbios"
}

func smbiosModeValue(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "emulate", "host", "sysinfo":
		return true
	default:
		return false
	}
}
