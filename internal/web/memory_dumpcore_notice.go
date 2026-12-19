package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidMemoryDumpCore reports that a readable domain memory element names
// dumpCore, but the value is empty or not on or off. An omitted memory
// element or an omitted dumpCore is not marked. Clock catchup slew is
// separate and does not fill this one. The notice never shows a switch and
// never changes memory.
func invalidMemoryDumpCore(domainXML string) bool {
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
			if !domainMemoryElement(stack) {
				continue
			}
			value, ok := attrValue(node.Attr, "dumpCore")
			if !ok {
				continue
			}
			if !onOffText(value) {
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

func domainMemoryElement(stack []string) bool {
	return len(stack) >= 2 && stack[len(stack)-1] == "memory" && stack[len(stack)-2] == "domain"
}
