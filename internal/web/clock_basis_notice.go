package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidClockBasis reports that a readable clock with offset variable wrote
// basis, but the value is empty or not utc or localtime. An omitted basis, or
// any other offset, is not marked. The timezone notice is separate and does
// not fill this one. The notice never shows the basis and never changes the
// clock.
func invalidClockBasis(domainXML string) bool {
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
			if clockBasisElement(stack) {
				offset, ok := attrValue(node.Attr, "offset")
				if !ok || !strings.EqualFold(strings.TrimSpace(offset), "variable") {
					continue
				}
				value, ok := attrValue(node.Attr, "basis")
				if !ok {
					continue
				}
				if !clockBasisValue(value) {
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
}

func clockBasisElement(stack []string) bool {
	return len(stack) >= 2 && stack[len(stack)-1] == "clock" && stack[len(stack)-2] == "domain"
}

func clockBasisValue(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "utc", "localtime":
		return true
	default:
		return false
	}
}
