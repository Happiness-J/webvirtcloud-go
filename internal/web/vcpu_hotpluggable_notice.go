package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidVCPUHotpluggable reports that a readable vcpu element under vcpus
// names hotpluggable, but the value is empty or not yes or no. An omitted
// vcpu element or an omitted hotpluggable attribute is not marked. Memory
// dump core is separate and does not fill this one. The notice never shows
// a switch and never changes processors.
func invalidVCPUHotpluggable(domainXML string) bool {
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
			if !domainVCPUElement(stack) {
				continue
			}
			value, ok := attrValue(node.Attr, "hotpluggable")
			if !ok {
				continue
			}
			if !yesNoText(value) {
				return true
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func domainVCPUElement(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "vcpu" && stack[len(stack)-2] == "vcpus" && stack[len(stack)-3] == "domain"
}
