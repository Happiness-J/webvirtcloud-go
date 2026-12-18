package web

import (
	"encoding/xml"
	"io"
	"strconv"
	"strings"
)

// invalidClockStart reports that a readable clock with offset absolute wrote
// start, but the value is empty or not a non-negative integer. An omitted
// start, or any other offset, is not marked. The basis notice is separate and
// does not fill this one. The notice never shows the start and never changes
// the clock.
func invalidClockStart(domainXML string) bool {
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
			if clockStartElement(stack) {
				offset, ok := attrValue(node.Attr, "offset")
				if !ok || !strings.EqualFold(strings.TrimSpace(offset), "absolute") {
					continue
				}
				value, ok := attrValue(node.Attr, "start")
				if !ok {
					continue
				}
				if !clockStartValue(value) {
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

func clockStartElement(stack []string) bool {
	return len(stack) >= 2 && stack[len(stack)-1] == "clock" && stack[len(stack)-2] == "domain"
}

func clockStartValue(value string) bool {
	text := strings.TrimSpace(value)
	if text == "" || strings.HasPrefix(text, "+") || strings.HasPrefix(text, "-") {
		return false
	}
	number, err := strconv.ParseUint(text, 10, 64)
	if err != nil {
		return false
	}
	return text == strconv.FormatUint(number, 10)
}
